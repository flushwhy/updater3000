#ifndef LUA_MANAGER_H
#define LUA_MANAGER_H

#include <lua.h>
#include <lualib.h>
#include <lauxlib.h>

lua_State* lua_manager_init();

// Runs the specified script
int lua_manager_run_script(lua_State* L, const char* script_path);

// Closes the VM
void lua_manager_close(lua_State* L);

#endif // LUA_MANAGER_H