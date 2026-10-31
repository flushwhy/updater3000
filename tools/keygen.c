#include <stdio.h>
#include <stdint.h>
#include <windows.h>
#include <bcrypt.h>
#include "monocypher.h"
#include "monocypher-ed25519.h"

#pragma comment(lib, "bcrypt.lib")

// for testing only, do not use this in production, as it will print the secret key to the console

void print_hex(const char* label, const uint8_t* data, size_t len) {
    printf("%s: ", label);
    for (size_t i = 0; i < len; i++) {
        printf("%02x", data[i]);
    }
    printf("\n");
}

int main() {
    uint8_t seed[32];
    uint8_t public_key[32];
    uint8_t secret_key[64];

    if (BCryptGenRandom(NULL, seed, sizeof(seed), BCRYPT_USE_SYSTEM_PREFERRED_RNG) != 0) {
        fprintf(stderr, "Failed to generate random seed.\n");
        return 1;
    }

    crypto_ed25519_key_pair(secret_key, public_key, seed);

    printf("--- KEY GENERATED ---\n");
    print_hex("PUBLIC_KEY (Put this in xmake.lua)", public_key, 32);
    print_hex("SECRET_KEY (Keep this safe/private)", secret_key, 64);
    printf("---------------------\n");

    return 0;
}