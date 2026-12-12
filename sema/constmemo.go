package sema

import (
	"math"
	"unsafe"

	"github.com/jfetkotto/svparse/v2/svint"
)

// Hash returns a hash of the whole value: kind, bits and every element. Equal
// values hash alike, whatever slices hold their elements, so it can key a
// specialisation. A deep value is hashed only to maxDepth levels.
func (c Const) Hash() uint64 { return c.hash(false, 0) }

// identityHash is Hash with an aggregate hashed by the address of its element
// slice, so a large table passed again and again costs nothing to look up. Two
// equal aggregates held in different slices then hash apart: that only loses a
// hit, never gives a wrong one. Elements are never changed in place once
// shared (see Const.Elems), so the address stands for the content.
func (c Const) identityHash() uint64 { return c.hash(true, 0) }

func (c Const) hash(byAddr bool, depth int) uint64 {
	h := uint64(c.Kind)*0x9e3779b97f4a7c15 + 1
	mix := func(x uint64) {
		h ^= x
		h *= 1099511628211
		h ^= h >> 29
	}
	switch c.Kind {
	case ConstReal:
		mix(math.Float64bits(c.Real))
	case ConstString:
		for i := 0; i < len(c.Str); i++ {
			mix(uint64(c.Str[i]))
		}
		mix(c.Int.Hash())
	case ConstArray, ConstAssoc:
		mix(uint64(len(c.Elems)))
		mix(uint64(len(c.Keys)))
		switch {
		case len(c.Elems) == 0:
		case byAddr:
			mix(uint64(uintptr(unsafe.Pointer(&c.Elems[0]))))
			if len(c.Keys) > 0 {
				mix(uint64(uintptr(unsafe.Pointer(&c.Keys[0]))))
			}
		case depth < maxDepth:
			for _, e := range c.Elems {
				mix(e.hash(false, depth+1))
			}
			for _, k := range c.Keys {
				mix(k.hash(false, depth+1))
			}
		}
	case ConstObject:
		mix(uint64(uintptr(unsafe.Pointer(c.obj))))
	default:
		mix(c.Int.Hash())
	}
	return h
}

// Identical reports whether c and o are the same value, bit for bit: the same
// kind, the same width, signedness and every 0, 1, x and z of an integer, the
// same elements of an aggregate. It is exact where Hash is not, and says false
// for a value nested deeper than Hash looks, so "true" can be relied on.
func (c Const) Identical(o Const) bool { return sameConst(c, o, 0) }

// sameConst reports whether a and b are the same value, bit for bit. Two
// aggregates sharing their element slice are the same without a walk.
func sameConst(a, b Const, depth int) bool {
	if a.Kind != b.Kind || len(a.Elems) != len(b.Elems) || len(a.Keys) != len(b.Keys) || depth > maxDepth {
		return false
	}
	switch a.Kind {
	case ConstReal:
		return math.Float64bits(a.Real) == math.Float64bits(b.Real)
	case ConstString:
		return a.Str == b.Str && svint.Identical(a.Int, b.Int)
	case ConstArray, ConstAssoc:
		if len(a.Elems) > 0 && &a.Elems[0] == &b.Elems[0] && (len(a.Keys) == 0 || &a.Keys[0] == &b.Keys[0]) {
			return true
		}
		for i := range a.Elems {
			if !sameConst(a.Elems[i], b.Elems[i], depth+1) {
				return false
			}
		}
		for i := range a.Keys {
			if !sameConst(a.Keys[i], b.Keys[i], depth+1) {
				return false
			}
		}
		return true
	case ConstObject:
		return a.obj == b.obj
	}
	return svint.Identical(a.Int, b.Int)
}

// callMemo remembers the value of a constant function call, so a loop that
// asks the same question again does not run the body again. A function of
// constant arguments gives the same value every time (LRM 13.4.3: it may not
// touch anything but its own variables), so the only calls left out are those
// that wrote a class static or made an object, which Env.effects counts.
type callMemo struct {
	sym *Symbol
	h   uint64
}

type callResult struct {
	args []*Const
	res  Const
}

// memoLookup finds the value of calling sym with the arguments, or reports a
// miss together with the key to store a result under.
func (env *Env) memoLookup(sym *Symbol, args []*Const) (Const, callMemo, bool) {
	k := callMemo{sym: sym, h: uint64(len(args))}
	for _, a := range args {
		k.h *= 1099511628211
		if a != nil {
			k.h ^= a.identityHash()
		}
	}
	for _, r := range env.memo[k] {
		if sameArgs(r.args, args) {
			return r.res, k, true
		}
	}
	return Const{}, k, false
}

func sameArgs(x, y []*Const) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if (x[i] == nil) != (y[i] == nil) || x[i] != nil && !sameConst(*x[i], *y[i], 0) {
			return false
		}
	}
	return true
}

func (env *Env) memoStore(k callMemo, args []*Const, res Const) {
	if env.memo == nil {
		env.memo = map[callMemo][]callResult{}
	}
	env.memo[k] = append(env.memo[k], callResult{args: args, res: res})
}

// effect notes that something other than the function's own variables changed:
// what the calls run so far computed may no longer hold.
func (env *Env) effect() {
	env.effects++
	env.memo = nil
}
