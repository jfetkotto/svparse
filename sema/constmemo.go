package sema

import (
	"encoding/binary"
	"math"
	"math/bits"
	"unsafe"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Hash returns a hash of the whole value: kind, bits and every element. Equal
// values hash alike, whatever slices hold their elements and whether they are
// compact (see Const.Elems), so it can key a specialisation. A deep value is
// hashed only to maxDepth levels.
func (c Const) Hash() uint64 { return c.hash(false, 0) }

// identityHash is Hash with an aggregate hashed by the address of its element
// slice, so a large table passed again and again costs nothing to look up. Two
// equal aggregates held in different slices then hash apart: that only loses a
// hit, never gives a wrong one. Elements are never changed in place once
// shared (see Const.Elems), so the address stands for the content, with the
// runs of a compact value.
func (c Const) identityHash() uint64 { return c.hash(true, 0) }

// hashedEnd is how much of each end of a long string identityHash reads.
const hashedEnd = 1024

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
		s := c.Str
		if byAddr && len(s) > 2*hashedEnd {
			// The ends of a long string, so that calling a function with one
			// again and again costs little. Two that differ between them
			// hash alike, and are told apart where they are compared.
			mix(uint64(len(s)))
			s = s[:hashedEnd] + s[len(s)-hashedEnd:]
		}
		mix(uint64(len(s)))
		for ; len(s) >= 8; s = s[8:] {
			mix(binary.LittleEndian.Uint64([]byte(s[:8])))
		}
		for i := 0; i < len(s); i++ {
			mix(uint64(s[i]))
		}
		if c.wide != 0 {
			mix(1)
		}
	case ConstArray, ConstAssoc:
		mix(uint64(c.Len()))
		mix(uint64(len(c.Keys)))
		switch {
		case len(c.Elems) == 0:
		case byAddr:
			mix(uint64(uintptr(unsafe.Pointer(&c.Elems[0]))))
			mix(uint64(uintptr(unsafe.Pointer(c.runs))))
			if len(c.Keys) > 0 {
				mix(uint64(uintptr(unsafe.Pointer(&c.Keys[0]))))
			}
		case depth < maxDepth:
			// The elements are hashed as a polynomial in a fixed base modulo
			// a prime (see seqHash), which a run of a block given t times
			// adds to in O(log t) steps: so a compact value hashes in steps
			// of its items and runs, and as its plain form does, whatever
			// its runs.
			mix(c.seqHash(depth))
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

// seqHash hashes the elements of an array: the sum of h(e_i) B^(n-1-i)
// modulo the prime 2^61-1, h being each element's own hash. Appending a
// sequence of length m to one hashing to H gives H B^m plus its hash, and a
// block given t times sums a geometric series, so the hash depends on the
// elements alone, not on how runs group them.
func (c Const) seqHash(depth int) uint64 {
	const base = 0x1f3a5c7e9b2d4f61 % mersenne61
	var h uint64
	// A long string given to many elements is read once.
	var long map[*byte]uint64
	hashOf := func(e *Const) uint64 {
		if e.Kind != ConstString || len(e.Str) <= 2*hashedEnd {
			return e.hash(false, depth+1) % mersenne61
		}
		p := unsafe.StringData(e.Str)
		eh, ok := long[p]
		if !ok {
			if long == nil {
				long = map[*byte]uint64{}
			}
			eh = e.hash(false, depth+1) % mersenne61
			long[p] = eh
		}
		return eh
	}
	if c.runs == nil {
		for i := range c.Elems {
			h = addMod61(mulMod61(h, base), hashOf(&c.Elems[i]))
		}
		return h
	}
	for k, r := range c.runs.runs {
		var block uint64
		for i := range r.Len {
			block = addMod61(mulMod61(block, base), hashOf(&c.Elems[c.runs.first[k]+i]))
		}
		p := powMod61(base, uint64(r.Len))
		g, pt := geoMod61(p, uint64(r.Times))
		h = addMod61(mulMod61(h, pt), mulMod61(block, g))
	}
	return h
}

const mersenne61 = 1<<61 - 1

func addMod61(a, b uint64) uint64 {
	s := a + b
	if s >= mersenne61 {
		s -= mersenne61
	}
	return s
}

func mulMod61(a, b uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	// a*b = hi*2^64 + lo, and 2^61 is 1 modulo the prime.
	s := (lo & mersenne61) + (lo >> 61) + (hi << 3)
	for s >= mersenne61 {
		s -= mersenne61
	}
	return s
}

func powMod61(b, e uint64) uint64 {
	r := uint64(1)
	for ; e > 0; e >>= 1 {
		if e&1 == 1 {
			r = mulMod61(r, b)
		}
		b = mulMod61(b, b)
	}
	return r
}

// geoMod61 is 1 + p + ... + p^(t-1) and p^t, modulo the prime, in O(log t)
// steps.
func geoMod61(p, t uint64) (g, pt uint64) {
	if t == 0 {
		return 0, 1
	}
	if t%2 == 1 {
		g, pt = geoMod61(p, t-1)
		return addMod61(1, mulMod61(p, g)), mulMod61(p, pt)
	}
	g, pt = geoMod61(p, t/2)
	return mulMod61(g, addMod61(1, pt)), mulMod61(pt, pt)
}

// Identical reports whether c and o are the same value, bit for bit: the same
// kind, the same width, signedness and every 0, 1, x and z of an integer, the
// same elements of an aggregate. It is exact where Hash is not, and says false
// for a value nested deeper than Hash looks, so "true" can be relied on.
func (c Const) Identical(o Const) bool { return sameConst(c, o, 0) }

// sameConst reports whether a and b are the same value, bit for bit. Two
// aggregates sharing their element slice are the same without a walk.
func sameConst(a, b Const, depth int) bool {
	if a.Kind != b.Kind || a.Len() != b.Len() || len(a.Keys) != len(b.Keys) || depth > maxDepth {
		return false
	}
	switch a.Kind {
	case ConstReal:
		return math.Float64bits(a.Real) == math.Float64bits(b.Real)
	case ConstString:
		return a.Str == b.Str && a.wide == b.wide
	case ConstArray, ConstAssoc:
		if len(a.Elems) > 0 && len(b.Elems) > 0 && &a.Elems[0] == &b.Elems[0] && a.runs == b.runs && (len(a.Keys) == 0 || &a.Keys[0] == &b.Keys[0]) {
			return true
		}
		same := true
		eachPair(a, b, func(_ int, x, y Const) bool {
			same = sameConst(x, y, depth+1)
			return same
		})
		if !same {
			return false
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
	return a.wide == b.wide && svint.Identical(a.Int, b.Int)
}

// callMemo remembers the value of a constant function call, so a loop that
// asks the same question again does not run the body again. A function of
// constant arguments gives the same value every time (LRM 13.4.3: it may not
// touch anything but its own variables), so the only calls left out are those
// that wrote a class static or made an object, which Env.effects counts.
type callMemo struct {
	// A helper that calls a class method can read a parameter defined
	// before one invocation but after another (LRM 13.4.3).
	invocation ast.Expr
	// A function may have read a static property outside class parameter
	// evaluation, which must reject that read (LRM 13.4.3).
	noStaticReads bool
	sym           *Symbol
	h             uint64
}

type callResult struct {
	args []*Const
	res  Const
}

// memoLookup finds the value of calling sym with the arguments, or reports a
// miss together with the key to store a result under.
func (env *Env) memoLookup(sym *Symbol, args []*Const, noStaticReads bool, invocation ast.Expr) (Const, callMemo, bool) {
	k := callMemo{sym: sym, h: uint64(len(args)), noStaticReads: noStaticReads, invocation: invocation}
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
