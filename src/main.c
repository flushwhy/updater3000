#include "flushlua.h"
#include "lua_manger.h"

extern int verify_signature(const char* file_path, const char* sig_file);

__declspec(dllexport) int updater_init(const char* script_path) {
#ifndef UPDATER_SKIP_SCRIPT_SIG
    char sig_path[512];
    snprintf(sig_path, sizeof(sig_path), "%s.sig", script_path);
    if (!verify_signature(script_path, sig_path)) {
        fprintf(stderr, "updater: script signature invalid, aborting\n");
        return -2;
    }
#endif

    lua_State* L = lua_manager_init();
    if (!L) return -1;

    int result = lua_manager_run_script(L, script_path);
    lua_manager_close(L);
    return result;
}