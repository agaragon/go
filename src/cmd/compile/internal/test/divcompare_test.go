// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import "testing"

// Test comparisons of x/c with a constant.
// Each function checks all of them for one type and one c.
// q is the quotient computed without knowing c.

//go:noinline
func divOpaque[T int8 | uint8 | int64 | uint64](x, c T) T { return x / c }

type divCompare[T int8 | uint8 | int64 | uint64] struct {
	c, k                   T
	eq, ne, lt, le, gt, ge func(T) bool
}

func (d divCompare[T]) check(t *testing.T, x T) {
	t.Helper()
	q := divOpaque(x, d.c)
	if d.eq(x) != (q == d.k) || d.ne(x) != (q != d.k) ||
		d.lt(x) != (q < d.k) || d.le(x) != (q <= d.k) ||
		d.gt(x) != (q > d.k) || d.ge(x) != (q >= d.k) {
		t.Errorf("%T: wrong comparison of %d/%d with %d", x, x, d.c, d.k)
	}
}

var divCompare_int8 = []divCompare[int8]{
	{3, 0,
		func(x int8) bool { return x/3 == 0 },
		func(x int8) bool { return x/3 != 0 },
		func(x int8) bool { return x/3 < 0 },
		func(x int8) bool { return x/3 <= 0 },
		func(x int8) bool { return x/3 > 0 },
		func(x int8) bool { return x/3 >= 0 },
	},
	{3, 5,
		func(x int8) bool { return x/3 == 5 },
		func(x int8) bool { return x/3 != 5 },
		func(x int8) bool { return x/3 < 5 },
		func(x int8) bool { return x/3 <= 5 },
		func(x int8) bool { return x/3 > 5 },
		func(x int8) bool { return x/3 >= 5 },
	},
	{3, -5,
		func(x int8) bool { return x/3 == -5 },
		func(x int8) bool { return x/3 != -5 },
		func(x int8) bool { return x/3 < -5 },
		func(x int8) bool { return x/3 <= -5 },
		func(x int8) bool { return x/3 > -5 },
		func(x int8) bool { return x/3 >= -5 },
	},
	{3, 42,
		func(x int8) bool { return x/3 == 42 },
		func(x int8) bool { return x/3 != 42 },
		func(x int8) bool { return x/3 < 42 },
		func(x int8) bool { return x/3 <= 42 },
		func(x int8) bool { return x/3 > 42 },
		func(x int8) bool { return x/3 >= 42 },
	},
	{3, -42,
		func(x int8) bool { return x/3 == -42 },
		func(x int8) bool { return x/3 != -42 },
		func(x int8) bool { return x/3 < -42 },
		func(x int8) bool { return x/3 <= -42 },
		func(x int8) bool { return x/3 > -42 },
		func(x int8) bool { return x/3 >= -42 },
	},
	{8, 2,
		func(x int8) bool { return x/8 == 2 },
		func(x int8) bool { return x/8 != 2 },
		func(x int8) bool { return x/8 < 2 },
		func(x int8) bool { return x/8 <= 2 },
		func(x int8) bool { return x/8 > 2 },
		func(x int8) bool { return x/8 >= 2 },
	},
	{8, -2,
		func(x int8) bool { return x/8 == -2 },
		func(x int8) bool { return x/8 != -2 },
		func(x int8) bool { return x/8 < -2 },
		func(x int8) bool { return x/8 <= -2 },
		func(x int8) bool { return x/8 > -2 },
		func(x int8) bool { return x/8 >= -2 },
	},
	{8, 0,
		func(x int8) bool { return x/8 == 0 },
		func(x int8) bool { return x/8 != 0 },
		func(x int8) bool { return x/8 < 0 },
		func(x int8) bool { return x/8 <= 0 },
		func(x int8) bool { return x/8 > 0 },
		func(x int8) bool { return x/8 >= 0 },
	},
	{10, 12,
		func(x int8) bool { return x/10 == 12 },
		func(x int8) bool { return x/10 != 12 },
		func(x int8) bool { return x/10 < 12 },
		func(x int8) bool { return x/10 <= 12 },
		func(x int8) bool { return x/10 > 12 },
		func(x int8) bool { return x/10 >= 12 },
	},
	{10, -12,
		func(x int8) bool { return x/10 == -12 },
		func(x int8) bool { return x/10 != -12 },
		func(x int8) bool { return x/10 < -12 },
		func(x int8) bool { return x/10 <= -12 },
		func(x int8) bool { return x/10 > -12 },
		func(x int8) bool { return x/10 >= -12 },
	},
	{100, 1,
		func(x int8) bool { return x/100 == 1 },
		func(x int8) bool { return x/100 != 1 },
		func(x int8) bool { return x/100 < 1 },
		func(x int8) bool { return x/100 <= 1 },
		func(x int8) bool { return x/100 > 1 },
		func(x int8) bool { return x/100 >= 1 },
	},
	{127, 0,
		func(x int8) bool { return x/127 == 0 },
		func(x int8) bool { return x/127 != 0 },
		func(x int8) bool { return x/127 < 0 },
		func(x int8) bool { return x/127 <= 0 },
		func(x int8) bool { return x/127 > 0 },
		func(x int8) bool { return x/127 >= 0 },
	},
	{127, 1,
		func(x int8) bool { return x/127 == 1 },
		func(x int8) bool { return x/127 != 1 },
		func(x int8) bool { return x/127 < 1 },
		func(x int8) bool { return x/127 <= 1 },
		func(x int8) bool { return x/127 > 1 },
		func(x int8) bool { return x/127 >= 1 },
	},
	{127, -1,
		func(x int8) bool { return x/127 == -1 },
		func(x int8) bool { return x/127 != -1 },
		func(x int8) bool { return x/127 < -1 },
		func(x int8) bool { return x/127 <= -1 },
		func(x int8) bool { return x/127 > -1 },
		func(x int8) bool { return x/127 >= -1 },
	},
}

var divCompare_uint8 = []divCompare[uint8]{
	{3, 0,
		func(x uint8) bool { return x/3 == 0 },
		func(x uint8) bool { return x/3 != 0 },
		func(x uint8) bool { return x/3 < 0 },
		func(x uint8) bool { return x/3 <= 0 },
		func(x uint8) bool { return x/3 > 0 },
		func(x uint8) bool { return x/3 >= 0 },
	},
	{3, 5,
		func(x uint8) bool { return x/3 == 5 },
		func(x uint8) bool { return x/3 != 5 },
		func(x uint8) bool { return x/3 < 5 },
		func(x uint8) bool { return x/3 <= 5 },
		func(x uint8) bool { return x/3 > 5 },
		func(x uint8) bool { return x/3 >= 5 },
	},
	{3, 85,
		func(x uint8) bool { return x/3 == 85 },
		func(x uint8) bool { return x/3 != 85 },
		func(x uint8) bool { return x/3 < 85 },
		func(x uint8) bool { return x/3 <= 85 },
		func(x uint8) bool { return x/3 > 85 },
		func(x uint8) bool { return x/3 >= 85 },
	},
	{3, 84,
		func(x uint8) bool { return x/3 == 84 },
		func(x uint8) bool { return x/3 != 84 },
		func(x uint8) bool { return x/3 < 84 },
		func(x uint8) bool { return x/3 <= 84 },
		func(x uint8) bool { return x/3 > 84 },
		func(x uint8) bool { return x/3 >= 84 },
	},
	{10, 25,
		func(x uint8) bool { return x/10 == 25 },
		func(x uint8) bool { return x/10 != 25 },
		func(x uint8) bool { return x/10 < 25 },
		func(x uint8) bool { return x/10 <= 25 },
		func(x uint8) bool { return x/10 > 25 },
		func(x uint8) bool { return x/10 >= 25 },
	},
	{10, 24,
		func(x uint8) bool { return x/10 == 24 },
		func(x uint8) bool { return x/10 != 24 },
		func(x uint8) bool { return x/10 < 24 },
		func(x uint8) bool { return x/10 <= 24 },
		func(x uint8) bool { return x/10 > 24 },
		func(x uint8) bool { return x/10 >= 24 },
	},
	{200, 0,
		func(x uint8) bool { return x/200 == 0 },
		func(x uint8) bool { return x/200 != 0 },
		func(x uint8) bool { return x/200 < 0 },
		func(x uint8) bool { return x/200 <= 0 },
		func(x uint8) bool { return x/200 > 0 },
		func(x uint8) bool { return x/200 >= 0 },
	},
	{200, 1,
		func(x uint8) bool { return x/200 == 1 },
		func(x uint8) bool { return x/200 != 1 },
		func(x uint8) bool { return x/200 < 1 },
		func(x uint8) bool { return x/200 <= 1 },
		func(x uint8) bool { return x/200 > 1 },
		func(x uint8) bool { return x/200 >= 1 },
	},
	{255, 0,
		func(x uint8) bool { return x/255 == 0 },
		func(x uint8) bool { return x/255 != 0 },
		func(x uint8) bool { return x/255 < 0 },
		func(x uint8) bool { return x/255 <= 0 },
		func(x uint8) bool { return x/255 > 0 },
		func(x uint8) bool { return x/255 >= 0 },
	},
	{255, 1,
		func(x uint8) bool { return x/255 == 1 },
		func(x uint8) bool { return x/255 != 1 },
		func(x uint8) bool { return x/255 < 1 },
		func(x uint8) bool { return x/255 <= 1 },
		func(x uint8) bool { return x/255 > 1 },
		func(x uint8) bool { return x/255 >= 1 },
	},
}

var divCompare_int64 = []divCompare[int64]{
	{10, 0,
		func(x int64) bool { return x/10 == 0 },
		func(x int64) bool { return x/10 != 0 },
		func(x int64) bool { return x/10 < 0 },
		func(x int64) bool { return x/10 <= 0 },
		func(x int64) bool { return x/10 > 0 },
		func(x int64) bool { return x/10 >= 0 },
	},
	{10, 7,
		func(x int64) bool { return x/10 == 7 },
		func(x int64) bool { return x/10 != 7 },
		func(x int64) bool { return x/10 < 7 },
		func(x int64) bool { return x/10 <= 7 },
		func(x int64) bool { return x/10 > 7 },
		func(x int64) bool { return x/10 >= 7 },
	},
	{10, -7,
		func(x int64) bool { return x/10 == -7 },
		func(x int64) bool { return x/10 != -7 },
		func(x int64) bool { return x/10 < -7 },
		func(x int64) bool { return x/10 <= -7 },
		func(x int64) bool { return x/10 > -7 },
		func(x int64) bool { return x/10 >= -7 },
	},
	{1000000007, 123456,
		func(x int64) bool { return x/1000000007 == 123456 },
		func(x int64) bool { return x/1000000007 != 123456 },
		func(x int64) bool { return x/1000000007 < 123456 },
		func(x int64) bool { return x/1000000007 <= 123456 },
		func(x int64) bool { return x/1000000007 > 123456 },
		func(x int64) bool { return x/1000000007 >= 123456 },
	},
	{1099511627776, -9,
		func(x int64) bool { return x/1099511627776 == -9 },
		func(x int64) bool { return x/1099511627776 != -9 },
		func(x int64) bool { return x/1099511627776 < -9 },
		func(x int64) bool { return x/1099511627776 <= -9 },
		func(x int64) bool { return x/1099511627776 > -9 },
		func(x int64) bool { return x/1099511627776 >= -9 },
	},
	{10, 922337203685477580,
		func(x int64) bool { return x/10 == 922337203685477580 },
		func(x int64) bool { return x/10 != 922337203685477580 },
		func(x int64) bool { return x/10 < 922337203685477580 },
		func(x int64) bool { return x/10 <= 922337203685477580 },
		func(x int64) bool { return x/10 > 922337203685477580 },
		func(x int64) bool { return x/10 >= 922337203685477580 },
	},
	{10, -922337203685477580,
		func(x int64) bool { return x/10 == -922337203685477580 },
		func(x int64) bool { return x/10 != -922337203685477580 },
		func(x int64) bool { return x/10 < -922337203685477580 },
		func(x int64) bool { return x/10 <= -922337203685477580 },
		func(x int64) bool { return x/10 > -922337203685477580 },
		func(x int64) bool { return x/10 >= -922337203685477580 },
	},
	{10, 922337203685477579,
		func(x int64) bool { return x/10 == 922337203685477579 },
		func(x int64) bool { return x/10 != 922337203685477579 },
		func(x int64) bool { return x/10 < 922337203685477579 },
		func(x int64) bool { return x/10 <= 922337203685477579 },
		func(x int64) bool { return x/10 > 922337203685477579 },
		func(x int64) bool { return x/10 >= 922337203685477579 },
	},
	{(1 << 62), 1,
		func(x int64) bool { return x/(1<<62) == 1 },
		func(x int64) bool { return x/(1<<62) != 1 },
		func(x int64) bool { return x/(1<<62) < 1 },
		func(x int64) bool { return x/(1<<62) <= 1 },
		func(x int64) bool { return x/(1<<62) > 1 },
		func(x int64) bool { return x/(1<<62) >= 1 },
	},
	{(1 << 62), -1,
		func(x int64) bool { return x/(1<<62) == -1 },
		func(x int64) bool { return x/(1<<62) != -1 },
		func(x int64) bool { return x/(1<<62) < -1 },
		func(x int64) bool { return x/(1<<62) <= -1 },
		func(x int64) bool { return x/(1<<62) > -1 },
		func(x int64) bool { return x/(1<<62) >= -1 },
	},
	{(1<<63 - 1), 1,
		func(x int64) bool { return x/(1<<63-1) == 1 },
		func(x int64) bool { return x/(1<<63-1) != 1 },
		func(x int64) bool { return x/(1<<63-1) < 1 },
		func(x int64) bool { return x/(1<<63-1) <= 1 },
		func(x int64) bool { return x/(1<<63-1) > 1 },
		func(x int64) bool { return x/(1<<63-1) >= 1 },
	},
	{(1<<63 - 1), 0,
		func(x int64) bool { return x/(1<<63-1) == 0 },
		func(x int64) bool { return x/(1<<63-1) != 0 },
		func(x int64) bool { return x/(1<<63-1) < 0 },
		func(x int64) bool { return x/(1<<63-1) <= 0 },
		func(x int64) bool { return x/(1<<63-1) > 0 },
		func(x int64) bool { return x/(1<<63-1) >= 0 },
	},
}

var divCompare_uint64 = []divCompare[uint64]{
	{10, 0,
		func(x uint64) bool { return x/10 == 0 },
		func(x uint64) bool { return x/10 != 0 },
		func(x uint64) bool { return x/10 < 0 },
		func(x uint64) bool { return x/10 <= 0 },
		func(x uint64) bool { return x/10 > 0 },
		func(x uint64) bool { return x/10 >= 0 },
	},
	{10, 7,
		func(x uint64) bool { return x/10 == 7 },
		func(x uint64) bool { return x/10 != 7 },
		func(x uint64) bool { return x/10 < 7 },
		func(x uint64) bool { return x/10 <= 7 },
		func(x uint64) bool { return x/10 > 7 },
		func(x uint64) bool { return x/10 >= 7 },
	},
	{10, 1844674407370955161,
		func(x uint64) bool { return x/10 == 1844674407370955161 },
		func(x uint64) bool { return x/10 != 1844674407370955161 },
		func(x uint64) bool { return x/10 < 1844674407370955161 },
		func(x uint64) bool { return x/10 <= 1844674407370955161 },
		func(x uint64) bool { return x/10 > 1844674407370955161 },
		func(x uint64) bool { return x/10 >= 1844674407370955161 },
	},
	{10, 1844674407370955160,
		func(x uint64) bool { return x/10 == 1844674407370955160 },
		func(x uint64) bool { return x/10 != 1844674407370955160 },
		func(x uint64) bool { return x/10 < 1844674407370955160 },
		func(x uint64) bool { return x/10 <= 1844674407370955160 },
		func(x uint64) bool { return x/10 > 1844674407370955160 },
		func(x uint64) bool { return x/10 >= 1844674407370955160 },
	},
	{(1 << 63), 1,
		func(x uint64) bool { return x/(1<<63) == 1 },
		func(x uint64) bool { return x/(1<<63) != 1 },
		func(x uint64) bool { return x/(1<<63) < 1 },
		func(x uint64) bool { return x/(1<<63) <= 1 },
		func(x uint64) bool { return x/(1<<63) > 1 },
		func(x uint64) bool { return x/(1<<63) >= 1 },
	},
	{(1<<63 + 1), 1,
		func(x uint64) bool { return x/(1<<63+1) == 1 },
		func(x uint64) bool { return x/(1<<63+1) != 1 },
		func(x uint64) bool { return x/(1<<63+1) < 1 },
		func(x uint64) bool { return x/(1<<63+1) <= 1 },
		func(x uint64) bool { return x/(1<<63+1) > 1 },
		func(x uint64) bool { return x/(1<<63+1) >= 1 },
	},
	{(1<<64 - 1), 0,
		func(x uint64) bool { return x/(1<<64-1) == 0 },
		func(x uint64) bool { return x/(1<<64-1) != 0 },
		func(x uint64) bool { return x/(1<<64-1) < 0 },
		func(x uint64) bool { return x/(1<<64-1) <= 0 },
		func(x uint64) bool { return x/(1<<64-1) > 0 },
		func(x uint64) bool { return x/(1<<64-1) >= 0 },
	},
}

func TestDivCompare8(t *testing.T) {
	for i := range 256 {
		for _, d := range divCompare_int8 {
			d.check(t, int8(i))
		}
		for _, d := range divCompare_uint8 {
			d.check(t, uint8(i))
		}
	}
}

func TestDivCompare64(t *testing.T) {
	near := func(x uint64, check func(uint64)) {
		for d := range uint64(5) {
			check(x + d - 2)
		}
	}
	for _, d := range divCompare_int64 {
		check := func(x uint64) { d.check(t, int64(x)) }
		for _, x := range []int64{0, d.c, -d.c, d.c * d.k, d.c * (d.k + 1), d.c * (d.k - 1), 1 << 62, -1 << 63} {
			near(uint64(x), check)
		}
	}
	for _, d := range divCompare_uint64 {
		check := func(x uint64) { d.check(t, x) }
		for _, x := range []uint64{0, d.c, d.c * d.k, d.c * (d.k + 1), d.c * (d.k - 1), 1 << 63} {
			near(x, check)
		}
	}
}

var divCompareSink int

func benchmarkDivCompare[T int64 | uint64](b *testing.B, f func(xs []T) int) {
	xs := make([]T, 1024)
	s := uint64(88172645463325252)
	for i := range xs {
		s ^= s << 13
		s ^= s >> 7
		s ^= s << 17
		xs[i] = T(s % 2000)
	}
	for b.Loop() {
		divCompareSink = f(xs)
	}
}

func BenchmarkDivCompare(b *testing.B) {
	b.Run("Eq/uint64", func(b *testing.B) {
		benchmarkDivCompare(b, func(xs []uint64) (n int) {
			for _, x := range xs {
				if x/10 == 7 {
					n++
				}
			}
			return n
		})
	})
	b.Run("Eq/int64", func(b *testing.B) {
		benchmarkDivCompare(b, func(xs []int64) (n int) {
			for _, x := range xs {
				if x/10 == 7 {
					n++
				}
			}
			return n
		})
	})
	b.Run("Less/uint64", func(b *testing.B) {
		benchmarkDivCompare(b, func(xs []uint64) (n int) {
			for _, x := range xs {
				if x/60 < 15 {
					n++
				}
			}
			return n
		})
	})
	b.Run("Less/int64", func(b *testing.B) {
		benchmarkDivCompare(b, func(xs []int64) (n int) {
			for _, x := range xs {
				if x/60 < 15 {
					n++
				}
			}
			return n
		})
	})
}
