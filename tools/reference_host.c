#include "updater3000.h"

#include <stdio.h>
#include <stdlib.h>

#ifdef _WIN32
#include <windows.h>
typedef HMODULE library_handle;
static library_handle open_library(const char *path) { return LoadLibraryA(path); }
static void *load_symbol(library_handle library, const char *name) {
    return (void *)GetProcAddress(library, name);
}
static void close_library(library_handle library) { FreeLibrary(library); }
#else
#include <dlfcn.h>
typedef void *library_handle;
static library_handle open_library(const char *path) { return dlopen(path, RTLD_NOW | RTLD_LOCAL); }
static void *load_symbol(library_handle library, const char *name) { return dlsym(library, name); }
static void close_library(library_handle library) { dlclose(library); }
#endif

typedef updater_handle (*create_fn)(const char *, const char *, const char *, const char *);
typedef char *(*find_target_fn)(updater_handle, const char *, const char *, const char *, const char *, const char *);
typedef int (*install_fn)(updater_handle, const char *, const char *, const char *);
typedef int (*install_after_exit_fn)(updater_handle, const char *, const char *, const char *, const char *);
typedef char *(*last_error_fn)(updater_handle);
typedef void (*free_string_fn)(char *);
typedef void (*destroy_fn)(updater_handle);

#define LOAD_FUNCTION(variable, type, library, symbol) \
    type variable = (type)load_symbol(library, symbol); \
    if (!(variable)) { \
        fprintf(stderr, "Missing library export: %s\n", symbol); \
        close_library(library); \
        return 1; \
    }

static void print_updater_error(last_error_fn last_error, free_string_fn free_string, updater_handle handle) {
    char *message = last_error(handle);
    fprintf(stderr, "updater3000: %s\n", message ? message : "unknown error");
    if (message) free_string(message);
}

int main(int argc, char **argv) {
    if (argc != 13 && argc != 14) {
        fprintf(stderr,
            "Usage: %s <library> <metadata-url> <targets-url|-> <trusted-root> <state-dir> "
            "<product> <channel> <version> <platform> <architecture> <install-root> <destination> [helper-path]\n",
            argv[0]);
        return 2;
    }

    library_handle library = open_library(argv[1]);
    if (!library) {
        fprintf(stderr, "Could not load updater library: %s\n", argv[1]);
        return 1;
    }

    LOAD_FUNCTION(create, create_fn, library, "updater_create");
    LOAD_FUNCTION(find_target, find_target_fn, library, "updater_find_target");
    LOAD_FUNCTION(install, install_fn, library, "updater_install_target");
    LOAD_FUNCTION(install_after_exit, install_after_exit_fn, library, "updater_install_target_after_exit");
    LOAD_FUNCTION(last_error, last_error_fn, library, "updater_last_error");
    LOAD_FUNCTION(free_string, free_string_fn, library, "updater_free_string");
    LOAD_FUNCTION(destroy, destroy_fn, library, "updater_destroy");

    const char *targets_url = argv[3][0] == '-' ? NULL : argv[3];
    updater_handle handle = create(argv[2], targets_url, argv[4], argv[5]);
    if (!handle) {
        print_updater_error(last_error, free_string, 0);
        close_library(library);
        return 1;
    }

    char *target = find_target(handle, argv[6], argv[7], argv[8], argv[9], argv[10]);
    if (!target) {
        print_updater_error(last_error, free_string, handle);
        destroy(handle);
        close_library(library);
        return 1;
    }

    printf("Selected signed target: %s\n", target);
    int ok;
    if (argc == 14) {
        ok = install_after_exit(handle, target, argv[11], argv[12], argv[13]);
    } else {
        ok = install(handle, target, argv[11], argv[12]);
    }
    free_string(target);

    if (!ok) print_updater_error(last_error, free_string, handle);
    else puts("Update operation accepted.");

    destroy(handle);
    close_library(library);
    return ok ? 0 : 1;
}
