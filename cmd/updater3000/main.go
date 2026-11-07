package main

/*
#include <stdint.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"unsafe"

	core "github.com/flushwhy/updater3000"
)

const maxRootSize = 512 * 1024

type instance struct {
	mu      sync.Mutex
	client  *core.Client
	lastErr  string
	lastCode int
	closed   bool
}

var handles = struct {
	sync.RWMutex
	next       uint64
	instances  map[uint64]*instance
	createErr  string
	createCode int
}{instances: make(map[uint64]*instance)}

const (
	codeNone = iota
	codeInvalidArgument
	codeIO
	codeInitialization
	codeInvalidHandle
	codeMetadata
	codeInstall
)

func setCreateError(err error, code int) {
	handles.Lock()
	defer handles.Unlock()
	if err == nil {
		handles.createErr = ""
		handles.createCode = codeNone
	} else {
		handles.createErr = err.Error()
		handles.createCode = code
	}
}

func readTrustedRoot(filename string) ([]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open trusted root: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxRootSize+1))
	if err != nil {
		return nil, fmt.Errorf("read trusted root: %w", err)
	}
	if len(data) == 0 || len(data) > maxRootSize {
		return nil, fmt.Errorf("trusted root must be between 1 byte and %d bytes", maxRootSize)
	}
	return data, nil
}

func lookup(id uint64) *instance {
	handles.RLock()
	defer handles.RUnlock()
	return handles.instances[id]
}

func withInstance(id uint64, failureCode int, action func(*instance) error) C.int {
	inst := lookup(id)
	if inst == nil {
		return 0
	}

	inst.mu.Lock()
	defer inst.mu.Unlock()
	if inst.closed || inst.client == nil {
		inst.lastErr = "updater handle is closed"
		inst.lastCode = codeInvalidHandle
		return 0
	}
	if err := action(inst); err != nil {
		inst.lastErr = err.Error()
		inst.lastCode = failureCode
		return 0
	}
	inst.lastErr = ""
	inst.lastCode = codeNone
	return 1
}

//export updater_create
func updater_create(metadataURL, targetsURL, trustedRootPath, stateDir *C.char) C.uint64_t {
	if metadataURL == nil || trustedRootPath == nil || stateDir == nil {
		setCreateError(errors.New("metadata URL, trusted root path, and state directory are required"), codeInvalidArgument)
		return 0
	}

	root, err := readTrustedRoot(C.GoString(trustedRootPath))
	if err != nil {
		setCreateError(err, codeIO)
		return 0
	}

	targets := ""
	if targetsURL != nil {
		targets = C.GoString(targetsURL)
	}
	client, err := core.New(core.Config{
		MetadataURL: C.GoString(metadataURL),
		TargetsURL:  targets,
		TrustedRoot: root,
		StateDir:    C.GoString(stateDir),
	})
	if err != nil {
		setCreateError(err, codeInitialization)
		return 0
	}

	handles.Lock()
	defer handles.Unlock()
	handles.next++
	if handles.next == 0 {
		handles.next++
	}
	id := handles.next
	handles.instances[id] = &instance{client: client}
	handles.createErr = ""
	handles.createCode = codeNone
	return C.uint64_t(id)
}

//export updater_refresh
func updater_refresh(handle C.uint64_t) C.int {
	return withInstance(uint64(handle), codeMetadata, func(inst *instance) error {
		return inst.client.Refresh()
	})
}

//export updater_install_target
func updater_install_target(handle C.uint64_t, targetName, installRoot, destination *C.char) C.int {
	if targetName == nil || installRoot == nil || destination == nil {
		return withInstance(uint64(handle), codeInvalidArgument, func(*instance) error {
			return errors.New("target name, installation root, and destination are required")
		})
	}
	return withInstance(uint64(handle), codeInstall, func(inst *instance) error {
		return inst.client.InstallTarget(
			C.GoString(targetName),
			C.GoString(installRoot),
			C.GoString(destination),
		)
	})
}

//export updater_find_target
func updater_find_target(handle C.uint64_t, product, channel, version, platform, architecture *C.char) *C.char {
	if product == nil || channel == nil || version == nil || platform == nil || architecture == nil {
		withInstance(uint64(handle), codeInvalidArgument, func(*instance) error {
			return errors.New("product, channel, version, platform, and architecture are required")
		})
		return nil
	}
	var target core.Target
	if withInstance(uint64(handle), codeMetadata, func(inst *instance) error {
		var err error
		target, err = inst.client.FindTarget(core.TargetQuery{
			Product: C.GoString(product), Channel: C.GoString(channel),
			Version: C.GoString(version), Platform: C.GoString(platform),
			Architecture: C.GoString(architecture),
		})
		return err
	}) == 0 {
		return nil
	}
	return C.CString(target.Name)
}

//export updater_install_target_after_exit
func updater_install_target_after_exit(handle C.uint64_t, targetName, installRoot, destination, helperPath *C.char) C.int {
	if targetName == nil || installRoot == nil || destination == nil || helperPath == nil {
		return withInstance(uint64(handle), codeInvalidArgument, func(*instance) error {
			return errors.New("target name, installation root, destination, and helper path are required")
		})
	}
	return withInstance(uint64(handle), codeInstall, func(inst *instance) error {
		return inst.client.InstallTargetAfterExit(
			C.GoString(targetName),
			C.GoString(installRoot),
			C.GoString(destination),
			C.GoString(helperPath),
		)
	})
}

//export updater_last_error
func updater_last_error(handle C.uint64_t) *C.char {
	id := uint64(handle)
	if id == 0 {
		handles.RLock()
		message := handles.createErr
		handles.RUnlock()
		return C.CString(message)
	}
	inst := lookup(id)
	if inst == nil {
		return C.CString("invalid updater handle")
	}
	inst.mu.Lock()
	message := inst.lastErr
	inst.mu.Unlock()
	return C.CString(message)
}

//export updater_last_error_code
func updater_last_error_code(handle C.uint64_t) C.int {
	id := uint64(handle)
	if id == 0 {
		handles.RLock()
		code := handles.createCode
		handles.RUnlock()
		return C.int(code)
	}
	inst := lookup(id)
	if inst == nil {
		return C.int(codeInvalidHandle)
	}
	inst.mu.Lock()
	code := inst.lastCode
	inst.mu.Unlock()
	return C.int(code)
}

//export updater_free_string
func updater_free_string(value *C.char) {
	if value != nil {
		C.free(unsafe.Pointer(value))
	}
}

//export updater_destroy
func updater_destroy(handle C.uint64_t) {
	id := uint64(handle)
	handles.Lock()
	inst := handles.instances[id]
	delete(handles.instances, id)
	handles.Unlock()

	if inst != nil {
		inst.mu.Lock()
		inst.closed = true
		inst.client = nil
		inst.mu.Unlock()
	}
}

func main() {}
