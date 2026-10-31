#ifndef FLUSHLUA_H
#define FLUSHLUA_H

#include <stdio.h>
#include <lua.h>
#include <lualib.h>
#include <lauxlib.h>

#ifndef PUB_KEY
    #error "PUB_KEY must be defined at compile time via -DPUB_KEY=\"<64 hex chars>\""
#endif

#endif // FLUSHLUA_H