// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"internal/race"
	"strconv"
	"strings"
	"testing"
)

type namedBytes []byte
type namedString string

var appendSink []byte

// Test append([]byte(s), t...), which needs only one allocation.
func TestAppendToStringConv(t *testing.T) {
	for _, n := range []int{0, 1, 10, 64, 65, 1000} {
		s := strings.Repeat("s", n)
		for _, m := range []int{0, 1, 10, 64, 65, 1000} {
			u := strings.Repeat("u", m)
			b := []byte(u)
			var r [7][]byte
			allocs := [len(r)]float64{
				testing.AllocsPerRun(10, func() { r[0] = append([]byte(s), u...) }),
				testing.AllocsPerRun(10, func() { r[1] = append([]byte(s), b...) }),
				testing.AllocsPerRun(10, func() { r[2] = append([]byte("const"), u...) }),
				testing.AllocsPerRun(10, func() { r[3] = append(append([]byte(s), b...), u...) }),
				testing.AllocsPerRun(10, func() { r[4] = append([]byte(s+u), u...) }),
				testing.AllocsPerRun(10, func() { r[5] = append(namedBytes(namedString(s)), b...) }),
				testing.AllocsPerRun(10, func() { r[6] = append([]byte(s), []byte(nil)...) }),
			}
			for i, want := range [len(r)]string{s + u, s + u, "const" + u, s + u + u, s + u + u, s + u, s} {
				if got := string(r[i]); got != want {
					t.Errorf("n=%d m=%d: result %d is %q, want %q", n, m, i, got, want)
				}
				if r[i] == nil {
					t.Errorf("n=%d m=%d: result %d is nil", n, m, i)
				}
				if allocs[i] > 1 && !race.Enabled {
					t.Errorf("n=%d m=%d: result %d needed %v allocs, want at most 1", n, m, i, allocs[i])
				}
			}

			// The result doesn't share memory with the operands.
			for i := range r[1] {
				r[1][i] = 'z'
			}
			if string(b) != u {
				t.Errorf("n=%d m=%d: changing the result changed the operand", n, m)
			}
		}
	}
}

// The results of different iterations must not share a buffer.
func TestAppendToStringConvLoop(t *testing.T) {
	var all [][]byte
	for i := range 10 {
		all = append(all, append([]byte("n="), strconv.Itoa(i)...))
	}
	for i, b := range all {
		if want := "n=" + strconv.Itoa(i); string(b) != want {
			t.Errorf("got %q, want %q", b, want)
		}
	}
}

func BenchmarkAppendToStringConv(b *testing.B) {
	for _, n := range []int{8, 40, 1000} {
		s := strings.Repeat("s", n)
		b.Run("String/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				appendSink = append([]byte(s), s...)
			}
		})
		b.Run("Bytes/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			x := []byte(s)
			for b.Loop() {
				appendSink = append([]byte(s), x...)
			}
		})
	}
}
