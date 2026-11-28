#ifndef IPALAB_DYNAMIC_CODE_SUPPORT_H
#define IPALAB_DYNAMIC_CODE_SUPPORT_H

#include <stddef.h>
#include <stdint.h>
#include <sys/mman.h>
#include <unistd.h>

/* Match the 4 MiB translation buffer configured by the embedded engine. */
#define IPALAB_PROBE_BYTES (4u << 20)

typedef struct {
    size_t page_size;
    void *(*allocate)(size_t);
    int (*protect)(void *, size_t, int);
    int (*release)(void *, size_t);
} ipalab_memory_operations;

static int ipalab_probe_dynamic_code(const ipalab_memory_operations *ops) {
    if (!ops || !ops->page_size || ops->page_size > IPALAB_PROBE_BYTES ||
        IPALAB_PROBE_BYTES % ops->page_size || !ops->allocate ||
        !ops->protect || !ops->release) return 0;
    void *page = ops->allocate(IPALAB_PROBE_BYTES);
    if (page == MAP_FAILED || !page) return 0;
    int supported = 0;
    volatile unsigned char *bytes = (volatile unsigned char *)page;
    /* An untouched RW mapping can accept RX even when dirty pages cannot.
     * Touch every page, then repeat the engine's write/execute cycle. Never
     * request RWX, execute this mapping, or attempt to change entitlements. */
    for (int cycle = 0; cycle < 2; ++cycle) {
        if (cycle && ops->protect(page, IPALAB_PROBE_BYTES, PROT_READ | PROT_WRITE)) goto done;
        for (size_t offset = 0; offset < IPALAB_PROBE_BYTES; offset += ops->page_size)
            bytes[offset] = (unsigned char)(0xa5 + cycle);
        if (ops->protect(page, IPALAB_PROBE_BYTES, PROT_READ | PROT_EXEC)) goto done;
    }
    supported = 1;
done:
    if (ops->release(page, IPALAB_PROBE_BYTES)) supported = 0;
    return supported;
}

static void *ipalab_probe_allocate(size_t size) {
    return mmap(NULL, size, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANON, -1, 0);
}
static int ipalab_can_execute_dynamic_code(void) {
    const int size = getpagesize();
    const ipalab_memory_operations ops = {
        size > 0 ? (size_t)size : 0, ipalab_probe_allocate, mprotect, munmap
    };
    return ipalab_probe_dynamic_code(&ops);
}
#endif
