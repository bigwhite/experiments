#include <stdint.h>
#include <stdlib.h>

int32_t sum_abs(const int32_t *values, size_t n) {
    int32_t sum = 0;

    for (size_t i = 0; i < n; i++) {
        sum += values[i] < 0
            ? -values[i]
            : values[i];
    }

    return sum;
}
