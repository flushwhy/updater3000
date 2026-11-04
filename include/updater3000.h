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

/* Returns 0 on failure. Pass NULL for targets_url to use metadata_url/targets.
   The initial trusted root is read from trusted_root_path and must be provisioned
   by the host through a trusted installation channel. */
UPDATER3000_API updater_handle updater_create(
    char *metadata_url,
    char *targets_url,
    char *trusted_root_path,
    char *state_dir
);

/* Returns 1 on success and 0 on failure. */
UPDATER3000_API int updater_refresh(updater_handle handle);

/* destination is a slash-separated path relative to install_root.
   The target is authenticated by TUF before the destination is changed. */
UPDATER3000_API int updater_install_target(
    updater_handle handle,
    char *target_name,
    char *install_root,
    char *destination
);

/* Returns a newly allocated error string. Free it with updater_free_string.
   Use handle 0 to retrieve the most recent create/invalid-handle error. */
UPDATER3000_API char *updater_last_error(updater_handle handle);
UPDATER3000_API void updater_free_string(char *value);
UPDATER3000_API void updater_destroy(updater_handle handle);

#ifdef __cplusplus
}
#endif

#endif
