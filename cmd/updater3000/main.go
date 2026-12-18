package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	updater "github.com/flushwhy/updater3000"
)

const (
	maxConfigSize      = 1024 * 1024
	maxTrustedRootSize = 512 * 1024
)

var version = "dev"

type request struct {
	MetadataURL      string               `json:"metadata_url"`
	TargetsURL       string               `json:"targets_url"`
	TrustedRoot      string               `json:"trusted_root"`
	StateDir         string               `json:"state_dir"`
	TargetName       string               `json:"target_name"`
	TargetQuery      *updater.TargetQuery `json:"target_query"`
	InstallRoot      string               `json:"install_root"`
	Destination      string               `json:"destination"`
	InstallAfterExit bool                 `json:"install_after_exit"`
	WaitPID          int                  `json:"wait_pid"`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "--apply" {
		if err := runHelper(args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	if len(args) > 0 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println(version)
		return 0
	}

	flags := flag.NewFlagSet("updater3000 install", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	configPath := flags.String("config", "", "path to the updater request JSON")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: updater3000 install --config <request.json>")
		flags.PrintDefaults()
	}
	if len(args) == 0 || args[0] != "install" {
		flags.Usage()
		return 2
	}
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if *configPath == "" || flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	if err := installFromConfig(*configPath); err != nil {
		fmt.Fprintln(os.Stderr, "updater3000:", err)
		return 1
	}
	return 0
}

func installFromConfig(filename string) error {
	configPath, err := filepath.Abs(filename)
	if err != nil {
		return fmt.Errorf("resolve config path: %w", err)
	}
	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxConfigSize+1))
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if len(data) == 0 || len(data) > maxConfigSize {
		return fmt.Errorf("config must be between 1 byte and %d bytes", maxConfigSize)
	}

	var req request
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("config must contain exactly one JSON object")
	}
	if err := validateRequest(req); err != nil {
		return err
	}
	if req.InstallAfterExit && runtime.GOOS != "windows" {
		return errors.New("install_after_exit is only supported on Windows; close the application before updating")
	}

	base := filepath.Dir(configPath)
	resolve := func(value string) string {
		if filepath.IsAbs(value) {
			return value
		}
		return filepath.Join(base, value)
	}

	rootFile, err := os.Open(resolve(req.TrustedRoot))
	if err != nil {
		return fmt.Errorf("open trusted root: %w", err)
	}
	root, readErr := io.ReadAll(io.LimitReader(rootFile, maxTrustedRootSize+1))
	closeErr := rootFile.Close()
	if readErr != nil {
		return fmt.Errorf("read trusted root: %w", readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close trusted root: %w", closeErr)
	}
	if len(root) == 0 || len(root) > maxTrustedRootSize {
		return fmt.Errorf("trusted root must be between 1 byte and %d bytes", maxTrustedRootSize)
	}

	client, err := updater.New(updater.Config{
		MetadataURL: req.MetadataURL,
		TargetsURL:  req.TargetsURL,
		TrustedRoot: root,
		StateDir:    resolve(req.StateDir),
	})
	if err != nil {
		return fmt.Errorf("initialize updater: %w", err)
	}

	targetName := req.TargetName
	if req.TargetQuery != nil {
		target, err := client.FindTarget(*req.TargetQuery)
		if err != nil {
			return fmt.Errorf("select update: %w", err)
		}
		targetName = target.Name
	}

	installRoot := resolve(req.InstallRoot)
	if req.InstallAfterExit {
		executable, err := os.Executable()
		if err != nil {
			return fmt.Errorf("resolve updater executable: %w", err)
		}
		if err := client.InstallTargetAfterProcessExit(targetName, installRoot, req.Destination, executable, req.WaitPID); err != nil {
			return fmt.Errorf("schedule verified update: %w", err)
		}
		fmt.Printf("Update staged for %s; installation will finish after this process exits.\n", req.Destination)
		return nil
	}
	if err := client.InstallTarget(targetName, installRoot, req.Destination); err != nil {
		return fmt.Errorf("install verified update: %w", err)
	}
	fmt.Printf("Installed %s\n", req.Destination)
	return nil
}

func validateRequest(req request) error {
	if req.MetadataURL == "" || req.TrustedRoot == "" || req.StateDir == "" || req.InstallRoot == "" || req.Destination == "" {
		return errors.New("metadata_url, trusted_root, state_dir, install_root, and destination are required")
	}
	if (req.TargetName == "") == (req.TargetQuery == nil) {
		return errors.New("provide exactly one of target_name or target_query")
	}
	if req.InstallAfterExit && req.WaitPID <= 0 {
		return errors.New("wait_pid must be a positive host process ID when install_after_exit is true")
	}
	if !req.InstallAfterExit && req.WaitPID != 0 {
		return errors.New("wait_pid is only valid when install_after_exit is true")
	}
	if req.TargetQuery != nil {
		q := req.TargetQuery
		if q.Product == "" || q.Channel == "" || q.Version == "" || q.Platform == "" || q.Architecture == "" {
			return errors.New("target_query requires product, channel, version, platform, and architecture")
		}
	}
	return nil
}
