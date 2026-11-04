// Deterministic unit tests for the downloader's bounded write callback.
// Include the implementation so its private callback stays private to the DLL API.
#include "../src/download.c"

#include <assert.h>
#include <stdint.h>
#include <string.h>

static void test_normal_write(void) {
    FILE* fp = tmpfile();
    assert(fp != NULL);

    write_ctx ctx = { .fp = fp, .written = 0 };
    const char payload[] = "updater3000";

    assert(write_data((void*)payload, 1, sizeof(payload) - 1, &ctx) == sizeof(payload) - 1);
    assert(ctx.written == sizeof(payload) - 1);
    assert(fflush(fp) == 0);
    assert(fseek(fp, 0, SEEK_SET) == 0);

    char actual[sizeof(payload)] = {0};
    assert(fread(actual, 1, sizeof(payload) - 1, fp) == sizeof(payload) - 1);
    assert(memcmp(actual, payload, sizeof(payload) - 1) == 0);
    fclose(fp);
}

static void test_size_limit(void) {
    FILE* fp = tmpfile();
    assert(fp != NULL);

    write_ctx ctx = { .fp = fp, .written = (size_t)MAX_DOWNLOAD_SIZE - 2 };
    const char payload[] = "abc";

    assert(write_data((void*)payload, 1, sizeof(payload) - 1, &ctx) == 0);
    assert(ctx.written == (size_t)MAX_DOWNLOAD_SIZE - 2);
    fclose(fp);
}

static void test_multiplication_overflow(void) {
    FILE* fp = tmpfile();
    assert(fp != NULL);

    write_ctx ctx = { .fp = fp, .written = 0 };
    char byte = 'x';

    assert(write_data(&byte, SIZE_MAX, 2, &ctx) == 0);
    assert(ctx.written == 0);
    fclose(fp);
}

int main(void) {
    test_normal_write();
    test_size_limit();
    test_multiplication_overflow();
    puts("download callback: 3/3 tests passed");
    return 0;
}
