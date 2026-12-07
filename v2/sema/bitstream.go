package sema

import "github.com/jfetkotto/svparse/v2/svint"

// Bit-stream casting (LRM 6.24.3) lets an explicit cast move a value between
// types of the same total size when either is an unpacked struct or array:
// "other_t'(a)" with a an array of one enum and other_t an array of another.
// Only fixed-size types made of integral leaves are handled; a dynamically
// sized side has no size to compare until it has a value.

// streamWidth is the size of t as a bit stream.
func streamWidth(t Type, depth int) (int, bool) {
	if depth > maxDepth {
		return 0, false
	}
	switch rt := Resolve(t).(type) {
	case *UnpackedArray:
		w, ok := streamWidth(rt.Elem, depth+1)
		if !ok || w > 0 && rt.Range.Size() > maxElems/w {
			return 0, false
		}
		return w * rt.Range.Size(), true
	case *Struct:
		if !rt.Packed {
			total := 0
			for _, m := range rt.Members {
				w, ok := streamWidth(m.Type, depth+1)
				if !ok || total+w > maxElems {
					return 0, false
				}
				total += w
			}
			return total, true
		}
	}
	if !IsIntegral(t) {
		return 0, false
	}
	return Bits(t)
}

// bitStreamCast reports whether a cast from src to dst is a bit-stream cast.
func bitStreamCast(dst, src Type) bool {
	if !isUnpackedAggregate(dst) && !isUnpackedAggregate(src) {
		return false
	}
	d, ok1 := streamWidth(dst, 0)
	s, ok2 := streamWidth(src, 0)
	return ok1 && ok2 && d == s && d > 0
}

// pack appends the leaves of c, the first element or member first (it holds
// the most significant bits).
func pack(c Const, t Type, parts []svint.Value, depth int) ([]svint.Value, bool) {
	if depth > maxDepth {
		return nil, false
	}
	if c.Kind == ConstArray {
		var elemT func(i int) Type
		switch rt := Resolve(t).(type) {
		case *UnpackedArray:
			elemT = func(int) Type { return rt.Elem }
		case *Struct:
			if len(rt.Members) != len(c.Elems) {
				return nil, false
			}
			elemT = func(i int) Type { return rt.Members[i].Type }
		default:
			return nil, false
		}
		for i, e := range c.Elems {
			var ok bool
			if parts, ok = pack(e, elemT(i), parts, depth+1); !ok {
				return nil, false
			}
		}
		return parts, true
	}
	w, ok := Bits(t)
	if !ok || c.Kind != ConstInt || !c.Int.Valid() {
		return nil, false
	}
	return append(parts, c.Int.Resize(w)), true
}

// unpack builds a value of type t from the bits of v below bit hi, returning
// the first bit not used.
func unpack(v svint.Value, t Type, hi, depth int) (Const, int, bool) {
	if depth > maxDepth {
		return Const{}, 0, false
	}
	var n int
	var elemT func(i int) Type
	switch rt := Resolve(t).(type) {
	case *UnpackedArray:
		n, elemT = rt.Range.Size(), func(int) Type { return rt.Elem }
	case *Struct:
		if !rt.Packed {
			n, elemT = len(rt.Members), func(i int) Type { return rt.Members[i].Type }
		}
	}
	if elemT == nil {
		w, ok := Bits(t)
		if !ok || w < 1 || w > hi {
			return Const{}, 0, false
		}
		x := svint.Slice(v, hi-1, hi-w)
		if IsSigned(t) {
			x = x.AsSigned()
		}
		return intConst(x), hi - w, true
	}
	out := Const{Kind: ConstArray, Elems: make([]Const, n)}
	for i := range out.Elems {
		var ok bool
		if out.Elems[i], hi, ok = unpack(v, elemT(i), hi, depth+1); !ok {
			return Const{}, 0, false
		}
	}
	return out, hi, true
}

// castStream carries out a bit-stream cast of c from type src to type dst.
func (b *binder) castStream(c Const, dst, src Type) (Const, bool) {
	parts, ok := pack(c, src, nil, 0)
	if !ok {
		return Const{}, false
	}
	v := svint.Concat(parts...)
	if !v.Valid() {
		return Const{}, false
	}
	out, _, ok := unpack(v, dst, v.Width(), 0)
	b.environment().steps += len(parts)
	return out, ok
}
