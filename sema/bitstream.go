package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Bit-stream casting (LRM 6.24.3) converts between types that can be packed
// into a stream of bits: integral, packed and string types, unpacked arrays,
// structs and classes of those, and dynamically sized arrays of them. An
// associative array or a class can only be the source.

// streamShape describes a type as a bit stream.
type streamShape struct {
	fixed int // the bits of its fixed-size items
	// elem is the size of one element of the first dynamically sized item,
	// which a conversion into the type gives every bit left over; 0 if the
	// type has no dynamically sized item. It is -1 if that item's elements
	// are themselves dynamically sized.
	elem int
	// destination is false for a type that can only be converted from.
	destination bool
}

func (s streamShape) dynamic() bool { return s.elem != 0 }

// add appends an item to a shape.
func (s streamShape) add(m streamShape) (streamShape, bool) {
	s.fixed += m.fixed
	if s.elem == 0 {
		s.elem = m.elem
	}
	s.destination = s.destination && m.destination
	return s, s.fixed <= maxBitCount
}

// shapeOf is the shape of t, which fails for a type that is not a bit-stream
// type. Classes need their scopes, so they are handled by the binder.
func shapeOf(t Type, depth int) (streamShape, bool) {
	var memo typeMemo[Type, shaped]
	return shapeIn(t, depth, &memo)
}

// shaped is a shape worked out for a type, or the failure to.
type shaped struct {
	s  streamShape
	ok bool
}

func shapeIn(t Type, depth int, memo *typeMemo[Type, shaped]) (streamShape, bool) {
	none := streamShape{}
	if depth > maxDepth {
		return none, false
	}
	// of is a dynamically sized item with the given element type.
	of := func(elem Type, destination bool) (streamShape, bool) {
		e, ok := shapeIn(elem, depth+1, memo)
		if !ok {
			return none, false
		}
		size := e.fixed
		if e.dynamic() || size == 0 {
			size = -1
		}
		return streamShape{elem: size, destination: destination && e.destination}, true
	}
	switch rt := Resolve(t).(type) {
	case *UnpackedArray:
		e, ok := shapeIn(rt.Elem, depth+1, memo)
		n := rt.Range.Size()
		if !ok || rt.Range.open() || e.fixed > 0 && n > maxBitCount/e.fixed {
			return none, false
		}
		e.fixed *= n
		return e, true
	case *DynamicArray:
		return of(rt.Elem, true)
	case *Queue:
		return of(rt.Elem, true)
	case *AssocArray:
		return of(rt.Elem, false)
	case *Struct:
		if !rt.Packed {
			if r, ok := memo.get(rt); ok {
				return r.s, r.ok
			}
			r := memo.put(rt, membersShape(rt.Members, depth, memo))
			return r.s, r.ok
		}
	}
	if Resolve(t) == String {
		return streamShape{elem: 8, destination: true}, true // a dynamic array of bytes
	}
	if !IsIntegral(t) {
		return none, false
	}
	w, ok := Bits(t)
	return streamShape{fixed: w, destination: true}, ok
}

// membersShape is the shape of an unpacked struct with these members.
func membersShape(ms []Member, depth int, memo *typeMemo[Type, shaped]) shaped {
	total := streamShape{destination: true}
	for _, m := range ms {
		s, ok := shapeIn(m.Type, depth+1, memo)
		if !ok {
			return shaped{}
		}
		if total, ok = total.add(s); !ok {
			return shaped{}
		}
	}
	return shaped{total, true}
}

// fits reports whether a value of shape src can be known, before there is a
// value, not to be too big or too small for shape dst. A dynamically sized
// source is only checked when it has a value.
func fits(dst, src streamShape) bool {
	switch {
	case !dst.destination:
		return false
	case src.dynamic():
		return true
	case !dst.dynamic():
		return dst.fixed == src.fixed
	}
	rest := src.fixed - dst.fixed
	return rest >= 0 && (dst.elem < 0 || rest%dst.elem == 0)
}

// streamed reports whether a cast with such a side needs bit-stream rules
// rather than those for numbers and strings.
func streamed(t Type) bool {
	switch Resolve(t).(type) {
	case *DynamicArray, *Queue, *AssocArray:
		return true
	}
	return isUnpackedAggregate(t)
}

// bitStreamCast reports whether a cast from src to dst is a legal bit-stream
// cast, for types that are not classes.
func bitStreamCast(dst, src Type) bool {
	if !streamed(dst) && !streamed(src) {
		return false
	}
	d, ok1 := shapeOf(dst, 0)
	s, ok2 := shapeOf(src, 0)
	return ok1 && ok2 && fits(d, s)
}

// property is one property of a class, as a bit stream sees it.
type property struct {
	sym *Symbol
	typ Type
}

// properties are the instance properties of the class with scope cs, the base
// class's first, and whether any is local or protected.
func (b *binder) properties(cs *Scope, depth int) (out []property, hidden bool) {
	if cs == nil || depth > maxDepth {
		return nil, false
	}
	out, hidden = b.properties(b.m.superScope(cs), depth+1)
	decl, ok := cs.Node.(*ast.Class)
	if !ok {
		return out, hidden
	}
	for _, d := range decl.Body {
		v, ok := d.(*ast.Variable)
		if !ok {
			continue
		}
		sym, ok := cs.Own(v.Name)
		if !ok || isStaticProperty(sym) {
			continue
		}
		hidden = hidden || memberAccess(sym) != ""
		out = append(out, property{sym, b.typeOfSymbol(sym)})
	}
	return out, hidden
}

// classStreamCast reports whether a handle of class cl, which is the current
// instance if this is set, converts to dst as a bit stream.
func (b *binder) classStreamCast(dst Type, cl *Class, this bool) bool {
	props, hidden := b.properties(b.scopeOfClass(cl), 0)
	if hidden && !this {
		return false // LRM 6.24.3
	}
	src := streamShape{destination: true}
	for _, p := range props {
		s, ok := shapeOf(p.typ, 0)
		if !ok {
			return false
		}
		if src, ok = src.add(s); !ok {
			return false
		}
	}
	d, ok := shapeOf(dst, 0)
	return ok && fits(d, src)
}

// bitPacker collects the leaves of a value, the first of them holding the most
// significant bits.
type bitPacker struct {
	b     *binder
	parts []svint.Value
	bits  int
	wide  bool // stopped at a string that is too long
}

func (p *bitPacker) put(v svint.Value) bool {
	p.parts = append(p.parts, v)
	p.bits += v.Width()
	return p.bits <= maxWidth
}

func (p *bitPacker) pack(c Const, t Type, depth int) bool {
	if depth > maxDepth {
		return false
	}
	if c.Kind == ConstObject {
		if c.obj == nil {
			return false
		}
		props, _ := p.b.properties(c.obj.scope, 0)
		for _, pr := range props {
			if !p.pack(c.obj.fields[pr.sym], pr.typ, depth+1) {
				return false
			}
		}
		return true
	}
	if c.wide != 0 || len(c.Str) > maxIntText {
		p.wide = true
		return false
	}
	if Resolve(t) == String {
		if c.Kind != ConstString {
			return false
		}
		for i := 0; i < len(c.Str); i++ {
			if !p.put(svint.FromString(c.Str[i : i+1])) {
				p.wide = true
				return false
			}
		}
		return true
	}
	if c.Kind == ConstArray || c.Kind == ConstAssoc {
		var elemT func(i int) Type
		switch rt := Resolve(t).(type) {
		case *UnpackedArray:
			elemT = func(int) Type { return rt.Elem }
		case *DynamicArray:
			elemT = func(int) Type { return rt.Elem }
		case *Queue:
			elemT = func(int) Type { return rt.Elem }
		case *AssocArray:
			elemT = func(int) Type { return rt.Elem } // Elems are in index order
		case *Struct:
			if len(rt.Members) != c.Len() {
				return false
			}
			elemT = func(i int) Type { return rt.Members[i].Type }
		default:
			return false
		}
		// A compact array is read element by element; put stops the walk
		// once the stream is wider than any value can be.
		i := 0
		for e := range c.Elements() {
			if !p.pack(e, elemT(i), depth+1) {
				return false
			}
			i++
		}
		return true
	}
	w, ok := Bits(t)
	if !ok || c.Kind != ConstInt || !c.Int.Valid() {
		return false
	}
	return p.put(c.Int.Resize(w))
}

// bitUnpacker takes a value's items from the most significant end of v.
type bitUnpacker struct {
	b    *binder
	v    svint.Value
	hi   int // the bits not yet used
	rest int // the bits the first dynamically sized item takes
}

func (u *bitUnpacker) take(w int) (svint.Value, bool) {
	if w < 1 || w > u.hi {
		return svint.Value{}, false
	}
	x := svint.Slice(u.v, u.hi-1, u.hi-w)
	u.hi -= w
	return x, true
}

func (u *bitUnpacker) unpack(t Type, depth int) (Const, bool) {
	if depth > maxDepth {
		return Const{}, false
	}
	// dynamic fills a dynamically sized array: all the left-over bits for the
	// first such item, none for any later one.
	dynamic := func(elem Type) (Const, bool) {
		out := Const{Kind: ConstArray}
		if u.rest == 0 {
			return out, true
		}
		e, ok := shapeOf(elem, depth+1)
		if !ok || e.dynamic() || e.fixed < 1 || u.rest%e.fixed != 0 {
			return Const{}, false
		}
		n := u.rest / e.fixed
		if n > maxConstDense {
			return Const{}, false
		}
		u.rest = 0
		out.Elems = make([]Const, n)
		for i := range out.Elems {
			if out.Elems[i], ok = u.unpack(elem, depth+1); !ok {
				return Const{}, false
			}
		}
		return out, true
	}
	var n int
	var elemT func(i int) Type
	switch rt := Resolve(t).(type) {
	case *DynamicArray:
		return dynamic(rt.Elem)
	case *Queue:
		return dynamic(rt.Elem)
	case *UnpackedArray:
		n, elemT = rt.Range.Size(), func(int) Type { return rt.Elem }
	case *Struct:
		if !rt.Packed {
			n, elemT = len(rt.Members), func(i int) Type { return rt.Members[i].Type }
		}
	}
	if Resolve(t) == String {
		var sb strings.Builder
		if u.rest%8 != 0 {
			return Const{}, false
		}
		for ; u.rest > 0; u.rest -= 8 {
			x, ok := u.take(8)
			if !ok {
				return Const{}, false
			}
			// A string holds no zero bytes (LRM 6.16).
			if c, known := x.AsUnsigned().Uint64(); known && c != 0 {
				sb.WriteByte(byte(c))
			}
		}
		u.b.madeText(sb.Len())
		return strConst(sb.String()), true
	}
	if elemT == nil {
		w, ok := Bits(t)
		if !ok {
			return Const{}, false
		}
		x, ok := u.take(w)
		if !ok {
			return Const{}, false
		}
		if IsSigned(t) {
			x = x.AsSigned()
		}
		return intConst(x), true
	}
	if n > maxConstDense {
		return Const{}, false
	}
	out := Const{Kind: ConstArray, Elems: make([]Const, n)}
	for i := range out.Elems {
		var ok bool
		if out.Elems[i], ok = u.unpack(elemT(i), depth+1); !ok {
			return Const{}, false
		}
	}
	return out, true
}

// castStream carries out a bit-stream cast of c from type src to type dst. It
// fails if the value is the wrong size for dst.
//
// wide says that it failed because the text in c is longer than a stream here
// can be.
func (b *binder) castStream(c Const, dst, src Type) (out Const, wide, ok bool) {
	p := &bitPacker{b: b}
	if !p.pack(c, src, 0) {
		return Const{}, p.wide, false
	}
	d, ok := shapeOf(dst, 0)
	if !ok || p.bits < d.fixed || !d.dynamic() && p.bits != d.fixed {
		return Const{}, false, false
	}
	u := &bitUnpacker{b: b, hi: p.bits, rest: p.bits - d.fixed}
	if p.bits > 0 {
		u.v = svint.Concat(p.parts...)
		if !u.v.Valid() {
			return Const{}, false, false
		}
	}
	out, ok = u.unpack(dst, 0)
	b.environment().steps += len(p.parts)
	return out, false, ok && u.hi == 0 && u.rest == 0
}
