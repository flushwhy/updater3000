#include "lua_manger.h"
#include <stdio.h>

// Defined in download.c and verify.c
extern int l_http_download(lua_State* L);
extern int l_verify_signature(lua_State* L);

static const luaL_Reg updater_lib[] = {
    {"download",         l_http_download},
    {"verify_signature", l_verify_signature},
    {NULL, NULL}
};

lua_State* lua_manager_init(void) {
    lua_State* L = luaL_newstate();
    if (!L) return NULL;

    // LuaJIT (5.1) safe lib loading — open only what we need
    luaopen_base(L);
    luaopen_table(L);
    luaopen_string(L);
    luaopen_math(L);

    // Remove dangerous globals added by luaopen_base
    const char* blocked[] = {
        "dofile", "load", "loadfile", "loadstring",
        "require", "rawget", "rawset", "rawequal",
        "debug", "newproxy",
        NULL
    };
    for (int i = 0; blocked[i]; i++) {
        lua_pushnil(L);
        lua_setglobal(L, blocked[i]);
    }

    // Register the updater API
    luaL_newlib(L, updater_lib);
    lua_setglobal(L, "updater");

    return L;
}

int lua_manager_run_script(lua_State* L, const char* script_path) {
    if (luaL_dofile(L, script_path) != LUA_OK) {
        fprintf(stderr, "Lua Error: %s\n", lua_tostring(L, -1));
        lua_pop(L, 1);
        return 1;
    }
    return 0;
}

void lua_manager_close(lua_State* L) {
    if (L) lua_close(L);
}