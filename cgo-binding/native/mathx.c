#include "mathx.h"

int32_t CallCount = 0;

int32_t Add(int32_t a, int32_t b) {
	CallCount++;
	return a + b;
}

Point Midpoint(Point a, Point b) {
	CallCount++;
	Point p = {(a.x + b.x) / 2, (a.y + b.y) / 2};
	return p;
}

Complex CMul(Complex a, Complex b) {
	CallCount++;
	Complex z = {a.re * b.re - a.im * b.im, a.re * b.im + a.im * b.re};
	return z;
}