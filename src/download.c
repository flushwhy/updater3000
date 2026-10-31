#include <stdio.h>
#include <string.h>
#include <curl/curl.h>
#include "lua_manger.h"

typedef struct {
    FILE*  fp;
    size_t written;
} write_ctx;

static size_t write_data(void* ptr, size_t size, size_t nmemb, void* userdata) {
    write_ctx* ctx = (write_ctx*)userdata;
    size_t n = fwrite(ptr, size, nmemb, ctx->fp);
    ctx->written += n;
    return n;
}

// Returns 0 on success, 1 on failure.
// On failure, the partial output file is deleted.
int download_file(const char* url, const char* fileout) {
    CURL* curl = curl_easy_init();
    if (!curl) return 1;

    FILE* fp = fopen(fileout, "wb");
    if (!fp) { curl_easy_cleanup(curl); return 1; }

    write_ctx ctx = { .fp = fp, .written = 0 };

    curl_easy_setopt(curl, CURLOPT_URL,           url);
    curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, write_data);
    curl_easy_setopt(curl, CURLOPT_WRITEDATA,     &ctx);
    // TLS hardening
    curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 1L);
    curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 2L);
    // Sane limits
    curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
    curl_easy_setopt(curl, CURLOPT_MAXREDIRS,      5L);
    curl_easy_setopt(curl, CURLOPT_TIMEOUT,        30L);

    CURLcode res = curl_easy_perform(curl);
    curl_easy_cleanup(curl);
    fclose(fp);

    if (res != CURLE_OK) {
        remove(fileout);   // don't leave partial files behind
        return 1;
    }
    return 0;
}

int l_http_download(lua_State* L) {
    const char* url     = luaL_checkstring(L, 1);
    const char* fileout = luaL_checkstring(L, 2);
    lua_pushboolean(L, download_file(url, fileout) == 0);
    return 1;
}