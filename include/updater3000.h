#ifndef UPDATER3000_H
#define UPDATER3000_H

#include <stdint.h>

#if defined(_WIN32)
  #if defined(UPDATER3000_BUILD)
    #define UPDATER3000_API __declspec(dllexport)
  #else
    #define UPDATER3000_API __declspec(dllimport)
  #endif
#else
  #define UPDATER3000_API __attribute__((visibility("default")))
#endif

#ifdef __cplusplus
extern "C" {
#endif

typedef uint64_t updater_handle;

typedef enum updater_error_code {
    UPDATER_ERROR_NONE = 0,
    UPDATER_ERROR_INVALID_ARGUMENT = 1,
    UPDATER_ERROR_IO = 2,
    UPDATER_ERROR_INITIALIZATION = 3,
    UPDATER_ERROR_INVALID_HANDLE = 4,
    UPDATER_ERROR_METADATA = 5,
    UPDATER_ERROR_INSTALL = 6
} updater_error_code;

/* Returns 0 on failure. Pass NULL for targets_url to use metadata_url/targets.
   The initial trusted root is read from trusted_root_path and must be provisioned
   by the host through a trusted installation channel. */
UPDATER3000_API updater_handle updater_create(
    const char *metadata_url,
    const char *targets_url,
    const char *trusted_root_path,
    const char *state_dir
);

/* Returns a newly allocated TUF target name, or NULL on failure.
   Match fields are exact and come from signed target custom metadata.
   Free the returned name with updater_free_string. */
UPDATER3000_API char *updater_find_target(
    updater_handle handle,
    const char *product,
    const char *channel,
    const char *version,
    const char *platform,
    const char *architecture
);

/* Returns 1 on success and 0 on failure. */
UPDATER3000_API int updater_refresh(updater_handle handle);

/* destination is a slash-separated path relative to install_root.
   The target is authenticated by TUF before the destination is changed. */
UPDATER3000_API int updater_install_target(
    updater_handle handle,
    const char *target_name,
    const char *install_root,
    const char *destination
);

/* Windows only: stage the verified target and launch helper_path to replace it
   after the current process exits. Returns 1 when the helper was started.
   The helper executable must be shipped beside the updater library. */
UPDATER3000_API int updater_install_target_after_exit(
    updater_handle handle,
    const char *target_name,
    const char *install_root,
    const char *destination,
    const char *helper_path
);

/* Returns a newly allocated error string. Free it with updater_free_string.
   Use handle 0 to retrieve the most recent create/invalid-handle error. */
UPDATER3000_API char *updater_last_error(updater_handle handle);
UPDATER3000_API updater_error_code updater_last_error_code(updater_handle handle);
UPDATER3000_API void updater_free_string(char *value);
UPDATER3000_API void updater_destroy(updater_handle handle);

#ifdef __cplusplus
}
#endif

#endif
