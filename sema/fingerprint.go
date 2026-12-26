package sema

import (
	"fmt"
	"reflect"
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
	var subs typeMemo[Type, uint64]
	return fingerprintIn(t, depth, &subs)
}

// fingerprintIn is fingerprintAt with the fingerprints of the aggregates
// below the top already worked out in this walk, in subs: an aggregate used
// by many members, at any depth, is walked once (see typeMemo).
func fingerprintIn(t Type, depth int, subs *typeMemo[Type, uint64]) uint64 {
	t = Resolve(t)
	m := memoOf(t)
	if m != nil && m.ok.Load() {
		return m.v.Load()
	}
	if depth > 0 {
		if v, ok := subs.getAt(t, depth); ok {
			return v
		}
	}
	cuts := subs.cuts
	h := fpHash{v: fnvOffset, subs: subs}
	h.walk(t, depth)
	if m != nil && depth == 0 {
		m.v.Store(h.v)
		m.ok.Store(true)
	}
	if m != nil && depth > 0 {
		subs.putAt(t, h.v, depth, cuts)
	}
	return h.v
}

const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
)

// fpHash is a 64-bit FNV-1a hash written to directly. Each type is written as
// a tag byte, then fixed-width numbers and length-prefixed strings, so no two
// types write the same bytes. Elaboration asks for a fingerprint per parameter
// of every node; going through fmt cost about 5% of building blackparrot.
type fpHash struct {
	v uint64
	// seen numbers the aggregates already written, so that one used by many
	// members is walked once. It is made when the first aggregate is.
	seen map[Type]int
	// subs are the fingerprints of the aggregates within, for the walk
	// this hash is part of (see fingerprintIn).
	subs *typeMemo[Type, uint64]
}

func (h *fpHash) byte(b byte) {
	h.v ^= uint64(b)
	h.v *= fnvPrime
}

func (h *fpHash) u64(x uint64) {
	for range 8 {
		h.byte(byte(x))
		x >>= 8
	}
}

func (h *fpHash) int(x int) { h.u64(uint64(x)) }

func (h *fpHash) bool(b bool) {
	if b {
		h.byte(1)
	} else {
		h.byte(0)
	}
}

func (h *fpHash) str(s string) {
	h.int(len(s))
	for i := 0; i < len(s); i++ {
		h.byte(s[i])
	}
}

// ptr writes the identity of what p points to (a declaration, a parameter's
// symbol): the address, which does not move while the value is reachable.
func (h *fpHash) ptr(p any) {
	if p == nil {
		h.u64(0)
		return
	}
	v := reflect.ValueOf(p)
	if v.Kind() != reflect.Pointer {
		h.str(fmt.Sprintf("%T %v", p, p))
		return
	}
	h.u64(uint64(v.Pointer()))
}

func (h *fpHash) rng(r Range) {
	h.int(r.Left)
	h.int(r.Right)
}

// Tags, one per kind of type written.
const (
	tagDeep byte = iota + 1
	tagSame
	tagAgg
	tagInt
	tagReal
	tagSimple
	tagParam
	tagPacked
	tagUnpacked
	tagDynamic
	tagQueue
	tagAssoc
	tagStruct
	tagUnion
	tagEnum
	tagVirtual
	tagClass
	tagOther
	tagEnd
)

// values writes the values of parameters, each hashed separately and summed, as
// the maps have no order.
func (h *fpHash) values(params map[*Symbol]Const, types map[*Symbol]Type, depth int) {
	var sum uint64
	for sym, v := range params {
		e := fpHash{v: fnvOffset}
		e.ptr(sym)
		e.u64(v.Hash())
		sum += e.v
	}
	for sym, u := range types {
		e := fpHash{v: fnvOffset}
		e.ptr(sym)
		e.u64(fingerprintIn(u, depth+1, h.subs))
		sum += e.v
	}
	h.u64(sum)
}

func (h *fpHash) walk(t Type, depth int) {
	t = Resolve(t)
	if depth > maxDepth {
		if h.subs != nil {
			h.subs.cuts++
		}
		h.byte(tagDeep)
		h.ptr(t)
		return
	}
	if n, ok := h.seen[t]; ok {
		h.byte(tagSame)
		h.int(n)
		return
	}
	sub := func(u Type) {
		// An aggregate within t is written as its own fingerprint, which it
		// keeps.
		if u = Resolve(u); memoOf(u) != nil {
			h.byte(tagAgg)
			h.u64(fingerprintIn(u, depth+1, h.subs))
			return
		}
		h.walk(u, depth+1)
	}
	members := func(ms []Member) {
		if h.seen == nil {
			h.seen = map[Type]int{}
		}
		h.seen[t] = len(h.seen)
		h.int(len(ms))
		for _, m := range ms {
			h.str(m.Name)
			sub(m.Type)
		}
	}
	switch t := t.(type) {
	case *Integral:
		h.byte(tagInt)
		h.byte(byte(t.Base))
		h.bool(t.Signed)
		h.bool(t.HasRange)
		h.rng(t.Range)
	case *Real:
		h.byte(tagReal)
		h.byte(byte(t.Kind))
	case *simple:
		h.byte(tagSimple)
		h.str(t.name)
	case *TypeParam:
		h.byte(tagParam)
		h.ptr(t.sym)
	case *PackedArray:
		h.byte(tagPacked)
		h.rng(t.Range)
		sub(t.Elem)
	case *UnpackedArray:
		h.byte(tagUnpacked)
		h.rng(t.Range)
		sub(t.Elem)
	case *DynamicArray:
		h.byte(tagDynamic)
		sub(t.Elem)
	case *Queue:
		h.byte(tagQueue)
		h.int(t.Bound)
		sub(t.Elem)
	case *AssocArray:
		h.byte(tagAssoc)
		sub(t.Elem)
		h.bool(t.Index != nil)
		if t.Index != nil {
			sub(t.Index)
		}
	case *Struct:
		h.byte(tagStruct)
		h.ptr(t.decl)
		h.bool(t.Packed)
		h.bool(t.Signed)
		members(t.Members)
	case *Union:
		h.byte(tagUnion)
		h.ptr(t.decl)
		h.bool(t.Packed)
		h.bool(t.Signed)
		h.bool(t.Tagged)
		members(t.Members)
	case *Enum:
		h.byte(tagEnum)
		h.ptr(t.decl)
		h.int(len(t.Members))
		for _, m := range t.Members {
			h.str(m.Name)
			h.u64(m.Value.Hash())
		}
		h.bool(t.Base != nil)
		if t.Base != nil {
			sub(t.Base)
		}
	case *Class:
		if t.Generic == nil {
			h.byte(tagOther)
			h.str("class")
			h.ptr(t)
			break
		}
		// A specialization is the class it was made from and the values of
		// its parameters (LRM 8.25), which sameSpecialization compares.
		h.byte(tagClass)
		h.ptr(t.Generic)
		h.values(t.params, t.types, depth)
		h.bool(t.Elem != nil)
		if t.Elem != nil {
			sub(t.Elem)
		}
	case *VirtualInterface:
		h.byte(tagVirtual)
		h.str(t.Interface)
		h.str(t.Modport)
		// The members have the types these values give them (LRM 25.9).
		h.bool(t.partial)
		h.values(t.params, t.types, depth)
	default:
		// Anything else with no shape to compare: only itself.
		h.byte(tagOther)
		h.str(fmt.Sprintf("%T", t))
		h.ptr(t)
	}
	h.byte(tagEnd)
}
