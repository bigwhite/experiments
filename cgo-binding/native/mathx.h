#ifndef MATHX_H
#define MATHX_H

#include <stdint.h>

typedef struct {
	int32_t x, y;
} Point;

typedef struct {
	double re, im;
} Complex;

extern int32_t CallCount;

int32_t Add(int32_t a, int32_t b);
Point Midpoint(Point a, Point b);
Complex CMul(Complex a, Complex b);

#endif