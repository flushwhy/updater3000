#include <stdio.h>
#include <stdint.h>
#include <string.h>
#include <curl/curl.h>
#include "lua_manger.h"

#define MAX_DOWNLOAD_SIZE (256ULL * 1024ULL * 1024ULL)

typedef struct {
    FILE*  fp;
    size_t written;
} write_ctx;

static size_t write_data(void* ptr, size_t size, size_t nmemb, void* userdata) {
    write_ctx* ctx = (write_ctx*)userdata;

    if (size != 0 && nmemb > SIZE_MAX / size) return 0;

    size_t bytes = size * nmemb;
    if (bytes > MAX_DOWNLOAD_SIZE - ctx->written) return 0;

    size_t written = fwrite(ptr, 1, bytes, ctx->fp);
    ctx->written += written;
    return written;
}

// Returns 0 on success, 1 on failure.
// On failure, the partial output file is deleted.
int download_file(const char* url, const char* fileout) {
    CURL* curl = curl_easy_init();
    if (!curl) return 1;

    FILE* fp = fopen(fileout, "wb");
    if (!fp) {
        curl_easy_cleanup(curl);
        return 1;
    }

    write_ctx ctx = { .fp = fp, .written = 0 };

    curl_easy_setopt(curl, CURLOPT_URL, url);
    curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, write_data);
    curl_easy_setopt(curl, CURLOPT_WRITEDATA, &ctx);

    // Require HTTPS for both the initial request and redirects.
    curl_easy_setopt(curl, CURLOPT_PROTOCOLS_STR, "https");
    curl_easy_setopt(curl, CURLOPT_REDIR_PROTOCOLS_STR, "https");

    // TLS hardening.
    curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 1L);
    curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 2L);

    // Bound network work and reject HTTP error responses.
    curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
    curl_easy_setopt(curl, CURLOPT_MAXREDIRS, 5L);
    curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT, 10L);
    curl_easy_setopt(curl, CURLOPT_TIMEOUT, 30L);
    curl_easy_setopt(curl, CURLOPT_FAILONERROR, 1L);
    curl_easy_setopt(curl, CURLOPT_MAXFILESIZE_LARGE, (curl_off_t)MAX_DOWNLOAD_SIZE);

    CURLcode res = curl_easy_perform(curl);
    long response_code = 0;
    if (res == CURLE_OK) {
        curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &response_code);
    }

    curl_easy_cleanup(curl);
    int close_failed = fclose(fp) != 0;

    if (res != CURLE_OK || response_code < 200 || response_code >= 300 ||
        close_failed || ctx.written == 0) {
        remove(fileout);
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
