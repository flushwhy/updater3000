#include "updater3000.h"

#include <stdio.h>
#include <string.h>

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
typedef int (*refresh_fn)(updater_handle);
typedef char *(*find_target_fn)(updater_handle, const char *, const char *, const char *, const char *, const char *);
typedef int (*install_fn)(updater_handle, const char *, const char *, const char *);
typedef int (*install_after_exit_fn)(updater_handle, const char *, const char *, const char *, const char *);
typedef char *(*last_error_fn)(updater_handle);
typedef updater_error_code (*last_error_code_fn)(updater_handle);
typedef void (*free_string_fn)(char *);
typedef void (*destroy_fn)(updater_handle);

#define LOAD_FUNCTION(variable, type, library, symbol) \
    type variable = (type)load_symbol(library, symbol); \
    if (!(variable)) { \
        fprintf(stderr, "Missing library export: %s\n", symbol); \
        close_library(library); \
        return 1; \
    }

int main(int argc, char **argv) {
    if (argc != 2) {
        fprintf(stderr, "Usage: %s <updater3000-library>\n", argv[0]);
        return 2;
    }

    library_handle library = open_library(argv[1]);
    if (!library) {
        fprintf(stderr, "Could not load updater library: %s\n", argv[1]);
        return 1;
    }

    LOAD_FUNCTION(create, create_fn, library, "updater_create");
    LOAD_FUNCTION(refresh, refresh_fn, library, "updater_refresh");
    LOAD_FUNCTION(find_target, find_target_fn, library, "updater_find_target");
    LOAD_FUNCTION(install, install_fn, library, "updater_install_target");
    LOAD_FUNCTION(install_after_exit, install_after_exit_fn, library, "updater_install_target_after_exit");
    (void)refresh;
    (void)find_target;
    (void)install;
    (void)install_after_exit;
    LOAD_FUNCTION(last_error, last_error_fn, library, "updater_last_error");
    LOAD_FUNCTION(last_error_code, last_error_code_fn, library, "updater_last_error_code");
    LOAD_FUNCTION(free_string, free_string_fn, library, "updater_free_string");
    LOAD_FUNCTION(destroy, destroy_fn, library, "updater_destroy");

    const char *root_path = "dist/abi-smoke-root.json";
    FILE *root = fopen(root_path, "wb");
    if (!root) {
        fprintf(stderr, "Could not create ABI smoke-test root file\n");
        close_library(library);
        return 1;
    }
    int write_result = fputc('x', root);
    int close_result = fclose(root);
    if (write_result == EOF || close_result != 0) {
        remove(root_path);
        fprintf(stderr, "Could not write ABI smoke-test root file\n");
        close_library(library);
        return 1;
    }

    updater_handle handle = create("http://invalid.example/metadata", NULL, root_path, "dist/abi-smoke-state");
    if (handle != 0) {
        destroy(handle);
        remove(root_path);
        fprintf(stderr, "Invalid HTTP metadata URL was unexpectedly accepted\n");
        close_library(library);
        return 1;
    }

    char *message = last_error(0);
    updater_error_code code = last_error_code(0);
    int ok = code == UPDATER_ERROR_INITIALIZATION &&
             message != NULL && strstr(message, "HTTPS") != NULL;
    if (message) free_string(message);
    destroy(0);
    remove(root_path);
    close_library(library);

    if (!ok) {
        fprintf(stderr, "C ABI error reporting smoke test failed\n");
        return 1;
    }
    puts("C ABI load, exports, error reporting, and string ownership passed.");
    return 0;
}
