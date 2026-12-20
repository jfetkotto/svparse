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
	m      map[K]V
}

// memoAfter is how many results a walk works out before it keeps them.
const memoAfter = 32

func (w *typeMemo[K, V]) get(k K) (V, bool) {
	v, ok := w.m[k]
	return v, ok
}

// put keeps v for k, once enough has been worked out to make it worth it, and
// returns v.
func (w *typeMemo[K, V]) put(k K, v V) V {
	w.visits++
	if w.visits > memoAfter {
		if w.m == nil {
			w.m = map[K]V{}
		}
		w.m[k] = v
	}
	return v
}
