package sema

import (
	"fmt"
	"hash/fnv"
	"io"
	"sync/atomic"
)

// Fingerprint hashes what makes t the type it is. Two types with the same
// fingerprint type every expression alike and are equivalent to the same types
// (LRM 6.22), so an analysis done with one need not be done with the other.
// Names do not serve: two instances' "id_t" can be of different widths, and two
// enums that print the same are different types if declared apart.
//
// A struct, union or enum keeps its fingerprint once worked out: elaboration
// asks for the same few configuration types once per node (cva6: 137 types,
// 12,543 times), and a wide struct takes long to walk. The type is complete
// before it is published and never changed after (sema/concurrent.go), so the
// value is the same whichever goroutine works it out first.
func Fingerprint(t Type) uint64 { return fingerprintAt(t, 0) }

// fingerprintMemo is the fingerprint of the aggregate holding it, once known.
type fingerprintMemo struct {
	v  atomic.Uint64
	ok atomic.Bool
}

func memoOf(t Type) *fingerprintMemo {
	switch t := t.(type) {
	case *Struct:
		return &t.fp
	case *Union:
		return &t.fp
	case *Enum:
		return &t.fp
	}
	return nil
}

// fingerprintAt is Fingerprint of t met depth levels into another type. A
// value worked out below the top is not kept: the depth bound may have cut it
// short.
func fingerprintAt(t Type, depth int) uint64 {
	t = Resolve(t)
	m := memoOf(t)
	if m != nil && m.ok.Load() {
		return m.v.Load()
	}
	h := fnv.New64a()
	fingerprint(h, t, map[Type]int{}, depth)
	v := h.Sum64()
	if m != nil && depth == 0 {
		m.v.Store(v)
		m.ok.Store(true)
	}
	return v
}

// fingerprint writes t to w. seen numbers the aggregates already written, so
// that one used by many members is walked once.
func fingerprint(w io.Writer, t Type, seen map[Type]int, depth int) {
	t = Resolve(t)
	if depth > maxDepth {
		fmt.Fprintf(w, "deep %p;", t)
		return
	}
	if n, ok := seen[t]; ok {
		fmt.Fprintf(w, "same %d;", n)
		return
	}
	sub := func(u Type) {
		// An aggregate within t is written as its own fingerprint, which it
		// keeps.
		if u = Resolve(u); memoOf(u) != nil {
			fmt.Fprintf(w, "agg %x;", fingerprintAt(u, depth+1))
			return
		}
		fingerprint(w, u, seen, depth+1)
	}
	members := func(ms []Member) {
		seen[t] = len(seen)
		for _, m := range ms {
			fmt.Fprintf(w, "%q:", m.Name)
			sub(m.Type)
		}
	}
	switch t := t.(type) {
	case *Integral:
		fmt.Fprintf(w, "int %v %v %v %v;", t.Base, t.Signed, t.HasRange, t.Range)
	case *Real:
		fmt.Fprintf(w, "real %d;", t.Kind)
	case *simple:
		fmt.Fprintf(w, "%s;", t.name)
	case *TypeParam:
		fmt.Fprintf(w, "param %p;", t.sym)
	case *PackedArray:
		fmt.Fprintf(w, "packed %v of ", t.Range)
		sub(t.Elem)
	case *UnpackedArray:
		fmt.Fprintf(w, "unpacked %v of ", t.Range)
		sub(t.Elem)
	case *DynamicArray:
		fmt.Fprint(w, "dynamic of ")
		sub(t.Elem)
	case *Queue:
		fmt.Fprintf(w, "queue %d of ", t.Bound)
		sub(t.Elem)
	case *AssocArray:
		fmt.Fprint(w, "assoc of ")
		sub(t.Elem)
		if t.Index != nil {
			sub(t.Index)
		}
	case *Struct:
		fmt.Fprintf(w, "struct %p %v %v{", t.decl, t.Packed, t.Signed)
		members(t.Members)
		fmt.Fprint(w, "};")
	case *Union:
		fmt.Fprintf(w, "union %p %v %v %v{", t.decl, t.Packed, t.Signed, t.Tagged)
		members(t.Members)
		fmt.Fprint(w, "};")
	case *Enum:
		fmt.Fprintf(w, "enum %p{", t.decl)
		for _, m := range t.Members {
			fmt.Fprintf(w, "%q=%x,", m.Name, m.Value.Hash())
		}
		fmt.Fprint(w, "}of ")
		if t.Base != nil {
			sub(t.Base)
		}
	case *VirtualInterface:
		fmt.Fprintf(w, "virtual %q %q;", t.Interface, t.Modport)
	default:
		// A class, or anything else with no shape to compare: only itself.
		fmt.Fprintf(w, "%T %p;", t, t)
	}
}
