// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

/* mk-asr: a tiny helper around Telegram's tinyasr (GPL-3.0-or-later), live recognition.
 * usage: mk-asr model.tzf silero_vad.onnx [language]
 * stdin : repeated [uint32 sample count][int16 samples, 16 kHz mono]; a count of 0 ends the dictation
 * stdout: one JSON array of events per block, the line END after a dictation, or ERR message. */
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#include <windows.h>
#else
#include <time.h>
#endif
#include "tinyasr.h"

static uint8_t *slurp(const char *path, size_t *len) {
    FILE *f = fopen(path, "rb");
    if (!f) return NULL;
    fseek(f, 0, SEEK_END);
    long n = ftell(f);
    fseek(f, 0, SEEK_SET);
    uint8_t *b = n > 0 ? malloc((size_t)n) : NULL;
    if (b && fread(b, 1, (size_t)n, f) != (size_t)n) { free(b); b = NULL; }
    fclose(f);
    *len = b ? (size_t)n : 0;
    return b;
}

/* Monotonic seconds: lets the session slow its re-decodes down on a slow processor. */
static double now(void) {
#ifdef _WIN32
    LARGE_INTEGER t, f;
    QueryPerformanceCounter(&t);
    QueryPerformanceFrequency(&f);
    return (double)t.QuadPart / (double)f.QuadPart;
#else
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return (double)t.tv_sec + (double)t.tv_nsec * 1e-9;
#endif
}

int main(int argc, char **argv) {
    char err[512] = "";
#ifdef _WIN32
    _setmode(_fileno(stdin), _O_BINARY);
#endif
    if (argc < 3) return 2;
    const char *lang = argc > 3 ? argv[3] : "fa";
    size_t an = 0, vn = 0;
    uint8_t *a = slurp(argv[1], &an), *v = slurp(argv[2], &vn);
    if (!a || !v) { puts("ERR cannot read model files"); return 1; }
    tinyasr_models *m = tinyasr_load(a, an, v, vn, err, sizeof err);
    free(a);
    free(v);
    if (!m) { printf("ERR %s\n", err); return 1; }
    tinyasr_session *live = NULL;
    static int16_t in[16000];
    static float pcm[16000];
    uint32_t n;
    while (fread(&n, 4, 1, stdin) == 1 && n <= 16000) {
        if (n && fread(in, 2, n, stdin) != n) break;
        if (!live) {
            live = tinyasr_session_new(m, lang, now, 1 /* greedy */, 1 /* low CPU */, err, sizeof err);
            if (!live) { printf("ERR %s\n", err); fflush(stdout); return 1; }
        }
        const char *s;
        if (n) {
            for (uint32_t i = 0; i < n; i++) pcm[i] = in[i] / 32768.0f;
            s = tinyasr_session_push(live, pcm, n);
            if (s && s[0] == '[' && s[1] != ']') { puts(s); fflush(stdout); }
        } else {
            s = tinyasr_session_finish(live);
            if (s) puts(s);
            puts("END");
            fflush(stdout);
            tinyasr_session_free(live);
            live = NULL;
        }
    }
    tinyasr_session_free(live);
    tinyasr_free(m);
    return 0;
}
