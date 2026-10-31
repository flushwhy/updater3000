#include <stdio.h>
#include <windows.h>
#include <stdint.h>

typedef int (*updater_init_fn)(const char*);

// Load the DLL and grab the export
static updater_init_fn load_updater(void) {
    HMODULE dll = LoadLibraryA("updater3000.dll");
    if (!dll) {
        fprintf(stderr, "[test] Failed to load updater3000.dll (error %lu)\n", GetLastError());
        return NULL;
    }
    updater_init_fn fn = (updater_init_fn)GetProcAddress(dll, "updater_init");
    if (!fn) {
        fprintf(stderr, "[test] Failed to find updater_init export (error %lu)\n", GetLastError());
        FreeLibrary(dll);
        return NULL;
    }
    return fn;
}

// Write a small test file and return 1 on success
static int write_test_file(const char* path, const char* content) {
    FILE* f = fopen(path, "wb");
    if (!f) return 0;
    fputs(content, f);
    fclose(f);
    return 1;
}

// ---- Tests ----------------------------------------------------------------

static int test_bad_script(updater_init_fn updater_init) {
    printf("[test] bad script path -> ");
    int r = updater_init("nonexistent_script.lua");
    if (r != 0) { printf("PASS (returned %d)\n", r); return 1; }
    printf("FAIL (expected non-zero)\n");
    return 0;
}

static int test_verify_pass(updater_init_fn updater_init) {
    // This test requires you to have already run:
    //   keygen.exe           -> gives you PUBLIC_KEY + SECRET_KEY
    //   signer.exe dummy.dat <SECRET_KEY>  -> produces dummy.dat.sig
    // and compiled the DLL with the matching PUBLIC_KEY.
    printf("[test] verify valid signature -> ");

    // Write a lua script that verifies a pre-signed file
    const char* lua =
        "local ok = updater.verify_signature('dummy.dat', 'dummy.dat.sig')\n"
        "if ok then print('verify: PASS') else print('verify: FAIL') os.exit(1) end\n";

    if (!write_test_file("test_verify_pass.lua", lua)) {
        printf("SKIP (could not write lua)\n");
        return 1;
    }

    int r = updater_init("test_verify_pass.lua");
    if (r == 0) { printf("PASS\n"); return 1; }
    printf("FAIL (returned %d)\n", r);
    return 0;
}

static int test_verify_tampered(updater_init_fn updater_init) {
    printf("[test] verify tampered file -> ");

    // Write a file that does NOT match its signature
    if (!write_test_file("tampered.dat", "this content has been tampered with")) {
        printf("SKIP (could not write file)\n");
        return 1;
    }

    // Reuse the real sig from dummy.dat — it won't match tampered.dat
    const char* lua =
        "local ok = updater.verify_signature('tampered.dat', 'dummy.dat.sig')\n"
        "if not ok then print('tamper detected: PASS') else print('tamper NOT detected: FAIL') os.exit(1) end\n";

    if (!write_test_file("test_verify_tampered.lua", lua)) {
        printf("SKIP (could not write lua)\n");
        return 1;
    }

    int r = updater_init("test_verify_tampered.lua");
    if (r == 0) { printf("PASS\n"); return 1; }
    printf("FAIL (returned %d)\n", r);
    return 0;
}

static int test_download(updater_init_fn updater_init) {
    printf("[test] download file -> ");

    const char* lua =
        "local ok = updater.download('https://httpbin.org/bytes/64', 'downloaded.bin')\n"
        "if ok then print('download: PASS') else print('download: FAIL') os.exit(1) end\n";

    if (!write_test_file("test_download.lua", lua)) {
        printf("SKIP (could not write lua)\n");
        return 1;
    }

    int r = updater_init("test_download.lua");
    if (r == 0) { printf("PASS\n"); return 1; }
    printf("FAIL (returned %d)\n", r);
    return 0;
}

static int test_sandbox_blocked(updater_init_fn updater_init) {
    printf("[test] sandbox blocks os.execute -> ");

    // os is not loaded so this should error, causing updater_init to return non-zero
    const char* lua = "os.execute('echo should not run')\n";
    if (!write_test_file("test_sandbox.lua", lua)) {
        printf("SKIP (could not write lua)\n");
        return 1;
    }

    int r = updater_init("test_sandbox.lua");
    if (r != 0) { printf("PASS (blocked, returned %d)\n", r); return 1; }
    printf("FAIL (os.execute was not blocked)\n");
    return 0;
}

// ---------------------------------------------------------------------------

int main(void) {
    printf("=== updater3000 test host ===\n\n");

    updater_init_fn updater_init = load_updater();
    if (!updater_init) return 1;

    int passed = 0;
    int total  = 0;

    #define RUN(t) do { total++; passed += t(updater_init); } while(0)

    RUN(test_bad_script);
    RUN(test_sandbox_blocked);
    RUN(test_download);
    RUN(test_verify_pass);
    RUN(test_verify_tampered);

    #undef RUN

    printf("\n%d/%d tests passed\n", passed, total);
    return (passed == total) ? 0 : 1;
}