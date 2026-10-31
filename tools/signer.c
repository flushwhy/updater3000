#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "monocypher.h"
#include "monocypher-ed25519.h"

// Signs file_path using Ed25519, writing the 64-byte signature to "<file_path>.sig"
// secret_key is the full 64-byte Ed25519 secret key from crypto_ed25519_key_pair()
void sign_file(const char* file_path, const uint8_t secret_key[64]) {
    // 1. Read the entire file
    FILE* f = fopen(file_path, "rb");
    if (!f) {
        fprintf(stderr, "signer: could not open '%s'\n", file_path);
        return;
    }

    fseek(f, 0, SEEK_END);
    long fsize = ftell(f);
    fseek(f, 0, SEEK_SET);

    if (fsize <= 0) {
        fprintf(stderr, "signer: file is empty or unreadable\n");
        fclose(f);
        return;
    }

    uint8_t* buf = (uint8_t*)malloc((size_t)fsize);
    if (!buf) {
        fprintf(stderr, "signer: out of memory\n");
        fclose(f);
        return;
    }

    size_t read_bytes = fread(buf, 1, (size_t)fsize, f);
    fclose(f);

    if (read_bytes != (size_t)fsize) {
        fprintf(stderr, "signer: failed to read file\n");
        free(buf);
        return;
    }

    // 2. Sign using Ed25519 (SHA-512 variant — must match verifier)
    uint8_t signature[64];
    crypto_ed25519_sign(signature, secret_key, buf, (size_t)fsize);
    free(buf);

    // 3. Write signature to "<file_path>.sig"
    char sig_path[512];
    snprintf(sig_path, sizeof(sig_path), "%s.sig", file_path);

    FILE* out = fopen(sig_path, "wb");
    if (!out) {
        fprintf(stderr, "signer: could not write signature file '%s'\n", sig_path);
        return;
    }
    fwrite(signature, 1, 64, out);
    fclose(out);

    printf("Signed '%s' -> '%s'\n", file_path, sig_path);
}

int main(int argc, char* argv[]) {
    if (argc < 2) {
        fprintf(stderr, "Usage: signer <file> [secret_key_hex]\n");
        fprintf(stderr, "  secret_key_hex: 128 hex chars (64 bytes). If omitted, reads from SECRET_KEY env var.\n");
        return 1;
    }

    const char* file_path = argv[1];

    // Get secret key hex (128 chars = 64 bytes)
    const char* sk_hex = (argc >= 3) ? argv[2] : getenv("SECRET_KEY");
    if (!sk_hex || strlen(sk_hex) < 128) {
        fprintf(stderr, "signer: need 128-char hex secret key via argument or SECRET_KEY env var\n");
        return 1;
    }

    uint8_t secret_key[64];
    for (int i = 0; i < 64; i++) {
        unsigned int val;
        sscanf(sk_hex + 2 * i, "%02x", &val);
        secret_key[i] = (uint8_t)val;
    }

    sign_file(file_path, secret_key);
    return 0;
}