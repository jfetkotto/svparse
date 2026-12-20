package sema

// typeMemo keeps what a walk over the parts of a type found for each struct or
// union (or pair of them) it met, so that each is worked out once. A struct
// whose members are one type used twice, nested forty times ("typedef struct
// { t39 a; t39 b; } t40;"), has 2^40 paths to its innermost member but only
// forty types: a walk that followed every path would never end, and a size
// limit does not stop it, as the members may be one bit each.
//
// Most walks meet a few small structs, so the map is made only once
// memoAfter of them have been worked out: the common case allocates nothing.
// A memo lives for one walk, on the walker's stack, and is never shared, so it
// needs no lock and publishes nothing (sema/concurrent.go).
type typeMemo[K comparable, V any] struct {
	visits int
	m      map[K]memoEntry[V]
	// cuts counts the places a walk stopped at its depth bound (see
	// getAt).
	cuts int
}

// memoEntry is a result, the depth it was worked out at and whether the walk
// below it was cut short at the depth bound.
type memoEntry[V any] struct {
	v     V
	depth int
	cut   bool
}

// memoAfter is how many results a walk works out before it keeps them.
const memoAfter = 32

// get is the result kept for k, for a walk whose results do not depend on
// where it stopped (sizes and shapes fail as a whole when cut short).
func (w *typeMemo[K, V]) get(k K) (V, bool) {
	e, ok := w.m[k]
	return e.v, ok
}

// put keeps v for k, once enough has been worked out to make it worth it, and
// returns v.
func (w *typeMemo[K, V]) put(k K, v V) V {
	return w.putAt(k, v, 0, 0)
}

// getAt is the result kept for k, met depth levels in. One that was cut short
// at the depth bound is not the type's own (a walk asking "is any member
// four-state?" answers no for what it did not see), and serves only where k
// is met at least as deep, where a walk would be cut as short or shorter:
// higher up, k is worked out again, at most once per depth.
func (w *typeMemo[K, V]) getAt(k K, depth int) (V, bool) {
	e, ok := w.m[k]
	if !ok || e.cut && depth < e.depth {
		var zero V
		return zero, false
	}
	return e.v, true
}

// putAt is put for a result worked out depth levels in, by a walk whose cuts
// count was cutsBefore when it began on k.
func (w *typeMemo[K, V]) putAt(k K, v V, depth, cutsBefore int) V {
	w.visits++
	if w.visits > memoAfter {
		if w.m == nil {
			w.m = map[K]memoEntry[V]{}
		}
		w.m[k] = memoEntry[V]{v, depth, w.cuts != cutsBefore}
	}
	return v
}
