#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include "monocypher.h"
#include "monocypher-ed25519.h"
#include "lua_manger.h"
#include "flushlua.h"

// Convert a hex string of `len` bytes into raw bytes
static void hex_to_bytes(const char* hex, uint8_t* bytes, size_t len) {
    for (size_t i = 0; i < len; i++) {
        unsigned int val;
        sscanf(hex + 2 * i, "%02x", &val);
        bytes[i] = (uint8_t)val;
    }
}

int verify_signature(const char* file_path, const char* sig_file) {
    uint8_t public_key[32];
    uint8_t signature[64];

    hex_to_bytes(PUB_KEY, public_key, 32);

    // 1. Read signature file (must be exactly 64 bytes)
    FILE* sf = fopen(sig_file, "rb");
    if (!sf) return 0;
    size_t sig_bytes = fread(signature, 1, 64, sf);
    fclose(sf);
    if (sig_bytes != 64) return 0;

    // 2. Read target file into memory
    FILE* ff = fopen(file_path, "rb");
    if (!ff) return 0;

    fseek(ff, 0, SEEK_END);
    long fsize = ftell(ff);
    fseek(ff, 0, SEEK_SET);

    if (fsize <= 0) { fclose(ff); return 0; }

    uint8_t* file_buf = (uint8_t*)malloc((size_t)fsize);
    if (!file_buf) { fclose(ff); return 0; }  // null check BEFORE fread

    size_t read_bytes = fread(file_buf, 1, (size_t)fsize, ff);
    fclose(ff);  // was mistakenly fread(ff)

    if (read_bytes != (size_t)fsize) {
        free(file_buf);
        return 0;
    }

    // 3. Verify using Ed25519 (SHA-512 variant)
    // Returns 0 on success, -1 on failure
    int result = crypto_ed25519_check(signature, public_key, file_buf, (size_t)fsize);

    free(file_buf);
    return (result == 0) ? 1 : 0;
}

int l_verify_signature(lua_State* L) {
    const char* file_path = luaL_checkstring(L, 1);
    const char* sig_path  = luaL_checkstring(L, 2);

    int result = verify_signature(file_path, sig_path);

    lua_pushboolean(L, result);
    return 1;
}
