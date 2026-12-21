// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import "testing"

// Test comparisons of adjacent bytes with constants, which the compiler
// combines into comparisons of larger loads.

type byteCompareFields struct {
	a, b, c, d uint8
	e          uint32
}

//go:noinline
func byteCompareSlice4(b []byte) bool {
	return len(b) >= 4 && b[0] == 1 && b[1] == 2 && b[2] == 0xff && b[3] == 0x80
}

//go:noinline
func byteCompareSliceNe4(b []byte) bool {
	return len(b) < 4 || b[0] != 1 || b[1] != 2 || b[2] != 0xff || b[3] != 0x80
}

//go:noinline
func byteCompareString7(s string) int {
	if len(s) != 7 {
		return -1
	}
	if s[0] == 1 && s[1] == 2 && s[2] == 0xff && s[3] == 0x80 && s[4] == 5 && s[5] == 6 && s[6] == 7 {
		return 1
	}
	return 0
}

//go:noinline
func byteCompareReverse(b []byte) int {
	if len(b) <= 7 {
		return -1
	}
	if b[7] == 8 && b[6] == 7 && b[5] == 6 && b[4] == 5 && b[3] == 0x80 && b[2] == 0xff && b[1] == 2 && b[0] == 1 {
		return 1
	}
	return 0
}

//go:noinline
func byteCompareGap(b []byte) int {
	if 8 > len(b) {
		return -1
	}
	if b[1] == 2 && b[2] == 0xff && b[5] == 6 && b[6] == 7 && b[7] == 8 {
		return 1
	}
	return 0
}

//go:noinline
func byteCompareArray(x *[8]byte) bool {
	return x[0] == 1 && x[1] == 2 && x[2] == 0xff && x[3] == 0x80 &&
		x[4] == 5 && x[5] == 6 && x[6] == 7 && x[7] == 8
}

//go:noinline
func byteCompareStruct(x *byteCompareFields) bool {
	return x.a == 1 && x.b == 2 && x.c == 0xff && x.d == 0x80
}

// The bytes are compared twice, with contradictory constants the second time.
//
//go:noinline
func byteCompareTwice(b []byte) bool {
	if len(b) >= 2 && b[0] == 1 && b[1] == 2 {
		if b[0] == 1 && b[1] == 3 {
			return true
		}
	}
	return false
}

// The store between the comparisons can change the second byte.
//
//go:noinline
func byteCompareStore(b []byte, p *byte) bool {
	if len(b) < 2 || b[0] != 1 {
		return false
	}
	*p = 2
	return b[1] == 2
}

// The bytes are loaded before a store and compared after it,
// so a combined load can't replace the comparisons.
//
//go:noinline
func byteCompareLoadedEarly(x *[2]byte) bool {
	x0, x1 := x[0], x[1]
	x[0], x[1] = 8, 9
	return x0 == 1 && x1 == 2
}

// Like byteCompareLoadedEarly, with the store in a different block.
//
//go:noinline
func byteCompareLoadedEarlyLoop(x *[2]byte, n int) int {
	x0, x1 := x[0], x[1]
	for i := range n {
		x[i&1] = 9
	}
	if x0 == 1 && x1 == 2 {
		return 1
	}
	return 0
}

func TestByteCompareLoadedEarly(t *testing.T) {
	for _, x := range [][2]byte{{1, 2}, {1, 3}, {3, 2}, {8, 9}} {
		want := x == [2]byte{1, 2}
		y := x
		if got := byteCompareLoadedEarly(&y); got != want {
			t.Errorf("loadedEarly(%v) = %v, want %v", x, got, want)
		}
		y = x
		if got := byteCompareLoadedEarlyLoop(&y, 2) == 1; got != want {
			t.Errorf("loadedEarlyLoop(%v) = %v, want %v", x, got, want)
		}
	}
}

func TestByteCompare(t *testing.T) {
	good := [8]byte{1, 2, 0xff, 0x80, 5, 6, 7, 8}
	// Try the right bytes, and each byte with each wrong value.
	for i := range 8 {
		for v := range 256 {
			x := good
			x[i] = byte(v)
			ok := func(is ...int) bool {
				for _, i := range is {
					if x[i] != good[i] {
						return false
					}
				}
				return true
			}
			toInt := func(b bool) int {
				if b {
					return 1
				}
				return 0
			}
			first4 := ok(0, 1, 2, 3)
			f := byteCompareFields{x[0], x[1], x[2], x[3], 0}
			if got := byteCompareSlice4(x[:]); got != first4 {
				t.Errorf("slice4(%v) = %v", x, got)
			}
			if got := byteCompareSliceNe4(x[:]); got != !first4 {
				t.Errorf("sliceNe4(%v) = %v", x, got)
			}
			if got := byteCompareStruct(&f); got != first4 {
				t.Errorf("struct(%v) = %v", f, got)
			}
			if got := byteCompareString7(string(x[:7])); got != toInt(ok(0, 1, 2, 3, 4, 5, 6)) {
				t.Errorf("string7(%v) = %v", x[:7], got)
			}
			if got := byteCompareReverse(x[:]); got != toInt(x == good) {
				t.Errorf("reverse(%v) = %v", x, got)
			}
			if got := byteCompareGap(x[:]); got != toInt(ok(1, 2, 5, 6, 7)) {
				t.Errorf("gap(%v) = %v", x, got)
			}
			if got := byteCompareArray(&x); got != (x == good) {
				t.Errorf("array(%v) = %v", x, got)
			}
			if byteCompareTwice(x[:]) {
				t.Errorf("twice(%v) = true", x)
			}
		}
	}
	for n := range 4 {
		if byteCompareSlice4(good[:n]) || !byteCompareSliceNe4(good[:n]) {
			t.Errorf("wrong result for %d bytes", n)
		}
	}
	b := []byte{1, 9}
	if !byteCompareStore(b, &b[1]) {
		t.Errorf("comparison ignored a store")
	}
}

//go:noinline
func byteCompareNoLen(b []byte) bool {
	return b[0] == 1 && b[1] == 2
}

func TestByteComparePanic(t *testing.T) {
	if byteCompareNoLen([]byte{9}) {
		t.Errorf("wrong result for 1 byte")
	}
	defer func() {
		if recover() == nil {
			t.Errorf("no panic for index out of range")
		}
	}()
	byteCompareNoLen([]byte{1})
}

var byteCompareSink int

func BenchmarkByteCompare(b *testing.B) {
	buf := make([]byte, 1024)
	fill := func(s string) {
		for i := range buf {
			buf[i] = s[i%len(s)]
		}
	}
	magic := func(b *testing.B) {
		for b.Loop() {
			n := 0
			for i := 0; i+4 <= len(buf); i += 4 {
				if p := buf[i : i+4 : i+4]; byteCompareMagic(p) {
					n++
				}
			}
			byteCompareSink = n
		}
	}
	// All the bytes match.
	fill("%PDF")
	b.Run("Match", magic)
	// The first byte is different.
	fill("abcd")
	b.Run("Mismatch", magic)
	// The number of matching bytes is hard to predict.
	s := uint32(2463534242)
	for i := range buf {
		s ^= s << 13
		s ^= s >> 17
		s ^= s << 5
		buf[i] = "%PDF"[i%4]
		if s>>8%4 == 0 {
			buf[i] = 'x'
		}
	}
	b.Run("Random", magic)
}

//go:noinline
func byteCompareMagic(b []byte) bool {
	return len(b) >= 4 && b[0] == '%' && b[1] == 'P' && b[2] == 'D' && b[3] == 'F'
}
