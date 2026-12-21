// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssacompile

import (
	"cmp"
	"slices"

	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssa/block"
	"cmd/compile/internal/ssa/ssaop"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// combineCompares combines comparisons of adjacent bytes with constants, as in
//
//	len(b) >= 4 && b[0] == 'a' && b[1] == 'b' && b[2] == 'c' && b[3] == 'd'
//
// into comparisons of larger loads.
//
// The original code doesn't load b[1] if b[0] is not 'a'. The combined load
// does, so it is only correct if all the bytes are known to be in bounds
// before the first comparison. It is not enough that the bounds checks of the
// later loads are gone: prove could have used the result of an earlier
// comparison to remove them. See knownSize for the cases handled.
//
// The pass runs after prove, so that bounds checks don't get in the way, and
// before decompose builtin, so that the pointer and the length of a slice
// or string are still recognizable as such.
func combineCompares(f *ssa.Func) {
	if !f.Config.UnalignedOK {
		return
	}
	changed := false
	// Visit the start of a chain before the rest of it.
	po := f.Postorder()
	for i := len(po) - 1; i >= 0; i-- {
		if combineComparesFrom(po[i]) {
			changed = true
		}
	}
	if changed {
		f.InvalidateCFG()
	}
}

// A byteCompare is a comparison of a loaded byte with a constant
// that decides where control goes at the end of block b.
type byteCompare struct {
	b    *ssa.Block
	cmp  *ssa.Value // Eq8 or Neq8
	load *ssa.Value
	ptr  *ssa.Value // the address of the load is ptr+off
	off  int64
	val  uint8
	fail int // index of the successor of b if the byte is not val, for BlockIf
}

// asByteCompare returns the byteCompare for v.
func asByteCompare(b *ssa.Block, v *ssa.Value) (c byteCompare, ok bool) {
	switch v.Op {
	case ssaop.OpEq8:
		c.fail = 1
	case ssaop.OpNeq8:
		c.fail = 0
	default:
		return c, false
	}
	load, k := v.Args[0], v.Args[1]
	if load.Op == ssaop.OpConst8 {
		load, k = k, load
	}
	if load.Op != ssaop.OpLoad || k.Op != ssaop.OpConst8 {
		return c, false
	}
	if load.Block != b {
		// The memory may have changed since the load.
		return c, false
	}
	c.b, c.cmp, c.load, c.val = b, v, load, uint8(k.AuxInt)
	c.ptr = load.Args[0]
	for c.ptr.Op == ssaop.OpOffPtr || c.ptr.Op == ssaop.OpCopy {
		if c.ptr.Op == ssaop.OpOffPtr {
			c.off += c.ptr.AuxInt
		}
		c.ptr = c.ptr.Args[0]
	}
	return c, true
}

// combineComparesFrom combines the comparisons in the longest chain
// that starts at b. It reports whether it changed anything.
func combineComparesFrom(b *ssa.Block) bool {
	if b.Kind != block.BlockIf {
		return false
	}
	first, ok := asByteCompare(b, b.Controls[0])
	if !ok {
		return false
	}
	failEdge := b.Succs[first.fail]
	fail := failEdge.B
	size := int64(-1) // computed when needed
	chain := []byteCompare{first}

	// If not nil, the last comparison in chain doesn't control a branch.
	// It is instead the argument of this phi in block fail.
	var phi *ssa.Value

	for phi == nil {
		last := chain[len(chain)-1]
		next := last.b.Succs[last.fail^1].B
		// Skip what is left of bounds checks that prove removed.
		for next.Kind == block.BlockFirst && len(next.Preds) == 1 && isEmpty(next) {
			next = next.Succs[0].B
		}
		if len(next.Preds) != 1 || next == fail || next == b {
			break
		}

		var c byteCompare
		var newPhi *ssa.Value
		switch next.Kind {
		case block.BlockIf:
			c, ok = asByteCompare(next, next.Controls[0])
			if !ok || next.Succs[c.fail].B != fail || next.Succs[c.fail^1].B == fail ||
				hasDifferentiatedPhi(failEdge, next.Succs[c.fail]) {
				ok = false
			}
		case block.BlockPlain:
			ok = false
			if e := next.Succs[0]; e.B == fail {
				newPhi = comparePhi(failEdge, e)
				if newPhi != nil {
					c, ok = asByteCompare(next, newPhi.Args[e.I])
					// The phi must get the same value as if this
					// comparison failed when an earlier one fails.
					ok = ok && newPhi.Args[failEdge.I].AuxInt == int64(c.fail^1)
				}
			}
		default:
			ok = false
		}
		if !ok || c.ptr != first.ptr || c.load.MemoryArg() != first.load.MemoryArg() ||
			c.cmp.Uses != 1 || !onlyByteCompare(next, c) {
			break
		}
		if size < 0 {
			size = knownSize(b, first.ptr)
		}
		if c.off < 0 || c.off >= size {
			break
		}
		chain = append(chain, c)
		phi = newPhi
	}
	if len(chain) < 2 || first.off < 0 || first.off >= size {
		return false
	}

	// Find the loads to use. Each group is a run of adjacent bytes
	// whose length is a power of 2.
	type group struct {
		cs    []byteCompare // sorted by offset
		order int           // index in chain of the earliest comparison
	}
	order := make([]int, len(chain))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(chain[i].off, chain[j].off) })
	var groups []group
	for i := 0; i < len(order); {
		n := 1
		for i+n < len(order) && int64(n) < b.Func.Config.RegSize && chain[order[i+n]].off == chain[order[i]].off+int64(n) {
			n++
		}
		for n&(n-1) != 0 {
			n &= n - 1
		}
		g := group{order: slices.Min(order[i : i+n])}
		for _, j := range order[i : i+n] {
			g.cs = append(g.cs, chain[j])
		}
		groups = append(groups, g)
		i += n
	}
	if len(groups) == len(chain) {
		return false // nothing to combine
	}
	// Check first what the original code checks first.
	slices.SortFunc(groups, func(x, y group) int { return cmp.Compare(x.order, y.order) })

	// The blocks at the end of the chain get the new comparisons.
	// The other ones go unconditionally to the next block.
	mem := first.load.MemoryArg()
	drop := len(chain) - len(groups)
	for _, c := range chain[:drop] {
		c.b.RemoveEdge(c.fail)
		c.b.Kind = block.BlockPlain
		c.b.Likely = ssa.BranchUnknown
		c.b.ResetControls()
	}
	for i, g := range groups {
		c := chain[drop+i]
		v := combinedCompare(c, chain[g.order].cmp.Pos, g.cs, mem)
		if c.b.Kind == block.BlockIf {
			c.b.SetControl(v)
		} else {
			phi.SetArg(c.b.Succs[0].I, v)
		}
	}
	return true
}

// combinedCompare returns a value in c.b that compares the bytes of cs, which
// are adjacent and sorted by offset, with their constants.
// It uses the same condition (equal or not equal) as c.
func combinedCompare(c byteCompare, pos src.XPos, cs []byteCompare, mem *ssa.Value) *ssa.Value {
	b := c.b
	f := b.Func
	var val uint64
	for i, x := range cs {
		shift := 8 * i
		if f.Config.BigEndian {
			shift = 8 * (len(cs) - 1 - i)
		}
		val |= uint64(x.val) << shift
	}

	var eq, neq ssaop.Op
	var t *types.Type
	var k *ssa.Value
	switch len(cs) {
	case 1:
		t = types.Types[types.TUINT8]
		eq, neq, k = ssaop.OpEq8, ssaop.OpNeq8, f.ConstInt8(t, int8(val))
	case 2:
		t = types.Types[types.TUINT16]
		eq, neq, k = ssaop.OpEq16, ssaop.OpNeq16, f.ConstInt16(t, int16(val))
	case 4:
		t = types.Types[types.TUINT32]
		eq, neq, k = ssaop.OpEq32, ssaop.OpNeq32, f.ConstInt32(t, int32(val))
	case 8:
		t = types.Types[types.TUINT64]
		eq, neq, k = ssaop.OpEq64, ssaop.OpNeq64, f.ConstInt64(t, int64(val))
	default:
		f.Fatalf("bad number of bytes %d", len(cs))
	}
	op := eq
	if c.cmp.Op == ssaop.OpNeq8 {
		op = neq
	}
	ptr := b.NewValue1I(pos, ssaop.OpOffPtr, t.PtrTo(), cs[0].off, c.ptr)
	load := b.NewValue2(pos, ssaop.OpLoad, t, ptr, mem)
	return b.NewValue2(pos, op, types.Types[types.TBOOL], load, k)
}

// comparePhi returns the only phi in the target of x and y whose arguments
// for the two edges differ, if the one for x is a constant bool.
func comparePhi(x, y ssa.Edge) *ssa.Value {
	var phi *ssa.Value
	for _, v := range x.B.Values {
		if v.Op != ssaop.OpPhi || v.Args[x.I] == v.Args[y.I] {
			continue
		}
		if phi != nil || v.Args[x.I].Op != ssaop.OpConstBool {
			return nil
		}
		phi = v
	}
	return phi
}

// onlyByteCompare reports whether b does nothing else than the comparison c,
// so that it can run even if the comparisons before it fail.
func onlyByteCompare(b *ssa.Block, c byteCompare) bool {
	for _, v := range b.Values {
		switch {
		case v == c.cmp || v == c.load:
		case v.Op == ssaop.OpOffPtr || v.Op == ssaop.OpConst8:
		case v.Uses == 0 && v.Removeable():
		default:
			return false
		}
	}
	return true
}

// knownSize returns a number n such that the n bytes at ptr
// can be loaded at the end of block b, or 0 if it doesn't know.
func knownSize(b *ssa.Block, ptr *ssa.Value) int64 {
	switch ptr.Op {
	case ssaop.OpSlicePtr, ssaop.OpStringPtr:
		x := ptr.Args[0]
		if x.Type.IsSlice() && x.Type.Elem().Size() != 1 {
			return 0
		}
		// Look for conditions on the length that hold in b.
		size := int64(0)
		idom := b.Func.Idom()
		for p := idom[b.ID]; p != nil; b, p = p, idom[p.ID] {
			if p.Kind == block.BlockIf && len(b.Preds) == 1 && p.Succs[0].B != p.Succs[1].B {
				size = max(size, minLen(p.Controls[0], b.Preds[0].I == 0, x))
			}
		}
		return size
	}
	if ptr.Type.IsPtr() {
		// A pointer to an array or a struct. The code loads one of
		// its bytes already, so it is not nil.
		// Ignore large types: unsafe code uses pointers to them, like
		// (*[1 << 28]byte)(p), for memory whose size isn't known.
		const maxSize = 1 << 10
		if t := ptr.Type.Elem(); (t.IsArray() || t.IsStruct()) && !t.NotInHeap() && t.Size() <= maxSize {
			return t.Size()
		}
	}
	return 0
}

// minLen returns the smallest possible length of the slice or string x
// when cond has the given value.
func minLen(cond *ssa.Value, val bool, x *ssa.Value) int64 {
	if len(cond.Args) != 2 {
		return 0
	}
	isLen := func(v *ssa.Value) bool {
		return (v.Op == ssaop.OpSliceLen || v.Op == ssaop.OpStringLen) && v.Args[0] == x
	}
	l, r := cond.Args[0], cond.Args[1]
	lk, lconst := getConst(l)
	rk, rconst := getConst(r)
	n := int64(0)
	switch cond.Op {
	case ssaop.OpEq64, ssaop.OpEq32:
		if val && isLen(l) && rconst {
			n = rk
		} else if val && isLen(r) && lconst {
			n = lk
		}
	case ssaop.OpNeq64, ssaop.OpNeq32:
		if !val && isLen(l) && rconst {
			n = rk
		} else if !val && isLen(r) && lconst {
			n = lk
		}
	case ssaop.OpLess64, ssaop.OpLess32, ssaop.OpLess64U, ssaop.OpLess32U, ssaop.OpIsInBounds:
		if val && lconst && isLen(r) { // k < len
			n = lk + 1
		} else if !val && isLen(l) && rconst { // !(len < k)
			n = rk
		}
	case ssaop.OpLeq64, ssaop.OpLeq32, ssaop.OpLeq64U, ssaop.OpLeq32U, ssaop.OpIsSliceInBounds:
		if val && lconst && isLen(r) { // k <= len
			n = lk
		} else if !val && isLen(l) && rconst { // !(len <= k)
			n = rk + 1
		}
	}
	return max(n, 0)
}
