// Package sema is the semantic model of a SystemVerilog design: the types of
// LRM 6, the symbol tables and scopes, name lookup, bound (typed) expressions,
// constant evaluation and the semantic checks, all built from the syntax tree.
// This file is the type system.
//
// A Type is immutable once built. Types declared with a name or a body (struct,
// union, enum, class) have identity: two separate declarations are different
// types even if they look alike (LRM 6.22.1), so they are compared by pointer.
package sema

import (
	"fmt"
	"maps"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Type is implemented by every type in this file. It is sealed.
type Type interface {
	// String spells the type as SystemVerilog source would.
	String() string
	isType()
}

// Base is the keyword of an integral built-in type.
type Base uint8

const (
	BaseBit Base = iota
	BaseLogic
	BaseReg
	BaseByte
	BaseShortint
	BaseInt
	BaseLongint
	BaseInteger
	BaseTime
)

var baseNames = [...]string{"bit", "logic", "reg", "byte", "shortint", "int", "longint", "integer", "time"}

func (b Base) String() string {
	if int(b) >= len(baseNames) {
		return "?"
	}
	return baseNames[b]
}

// ParseBase maps a keyword to its Base.
func ParseBase(name string) (Base, bool) {
	for i, n := range baseNames {
		if n == name {
			return Base(i), true
		}
	}
	return 0, false
}

// vector reports whether b is one of the types that take a packed range.
func (b Base) vector() bool { return b == BaseBit || b == BaseLogic || b == BaseReg }

// fourState reports whether the type holds x and z (LRM 6.11.2).
func (b Base) fourState() bool {
	return b == BaseLogic || b == BaseReg || b == BaseInteger || b == BaseTime
}

// defaultSigned is the signedness when the source says nothing (LRM 6.11.3).
func (b Base) defaultSigned() bool {
	switch b {
	case BaseByte, BaseShortint, BaseInt, BaseLongint, BaseInteger:
		return true
	}
	return false
}

func (b Base) atomWidth() int {
	switch b {
	case BaseByte:
		return 8
	case BaseShortint:
		return 16
	case BaseInt, BaseInteger:
		return 32
	case BaseLongint, BaseTime:
		return 64
	}
	return 1
}

// Range is a dimension [Left:Right]. Left may be below Right (an ascending
// range), which matters for how bit and element indices map to positions.
type Range struct{ Left, Right int }

// Size is the number of elements the range spans.
func (r Range) Size() int {
	if r.Left >= r.Right {
		return r.Left - r.Right + 1
	}
	return r.Right - r.Left + 1
}

// openRange is a range that a parameter decides, in types worked out where no
// parameter has a value (see Env.open). It has more elements than dimRange lets any
// range have, whatever its bounds, so it is never one that is written, and few
// enough for the arithmetic on sizes in 32 bits. Such a type stays in the
// environment it was made in.
var openRange = Range{1 << 30, 1}

func (r Range) open() bool { return r == openRange }

// openSize reports whether the size of t, or of anything in it, is one a
// parameter decides (see openRange).
func openSize(t Type) bool { return openSizeIn(t, map[Type]bool{}) }

func openSizeIn(t Type, seen map[Type]bool) bool {
	switch t := Resolve(t).(type) {
	case *Integral:
		return t.Range.open()
	case *Enum:
		return openSizeIn(t.Base, seen)
	case *PackedArray:
		return t.Range.open() || openSizeIn(t.Elem, seen)
	case *UnpackedArray:
		return t.Range.open() || openSizeIn(t.Elem, seen)
	case *DynamicArray, *Queue:
		return openSizeIn(elemOf(t), seen)
	case *AssocArray:
		return openSizeIn(t.Elem, seen) || t.Index != nil && openSizeIn(t.Index, seen)
	case *Struct:
		return openMembers(t, t.Members, seen)
	case *Union:
		return openMembers(t, t.Members, seen)
	}
	return false
}

func openMembers(t Type, members []Member, seen map[Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	for _, m := range members {
		if openSizeIn(m.Type, seen) {
			return true
		}
	}
	return false
}

func (r Range) String() string { return fmt.Sprintf("[%d:%d]", r.Left, r.Right) }

// maxWidth bounds a vector's width and any count of bits (a packed array, a
// struct, $bits), so that widths stay within what svint can represent and
// arithmetic on them cannot overflow. LRM 6.9.1 lets an implementation limit a
// vector's width and asks for at least 65536 bits.
const maxWidth = svint.MaxWidth

// maxElems bounds the number of elements of each fixed-size unpacked
// dimension, and the items one assignment pattern expands to. LRM 7.4.2 lets
// an implementation limit the size of an array and asks for at least 16777216
// (2^24) elements, so this is that number. Dimensions nested in one type are
// not limited together by it: maxObjectBits bounds the whole. A type over
// either is reported as a limit of this tool, citing no clause.
const maxElems = 1 << 24

// maxObjectBits bounds the size of an unpacked array or struct: 2^31-1 bytes,
// the limit slang sets (its ObjectTooLarge). Each element counts the bits of
// its value, at least one, as $bits counts them, whatever its number of
// states (see objectBits).
const maxObjectBits int64 = math.MaxInt32 * 8

// objectBits is the size in bits of an object of type t, as maxObjectBits
// counts it: an unpacked array is its elements, an unpacked struct its
// members and an unpacked union its widest member; anything else is its $bits,
// or one bit if it has none (a string, a handle, a dynamic array). It fails
// over maxObjectBits, without overflow.
func objectBits(t Type) (int64, bool) {
	var memo typeMemo[Type, int64]
	n := objectBitsIn(t, &memo, 0)
	return n, n >= 0
}

// objectBitsIn is objectBits, -1 for a failure. Each struct or union is sized
// once (see typeMemo); one sized below the depth bound is sized again where
// it is met higher up.
func objectBitsIn(t Type, memo *typeMemo[Type, int64], depth int) int64 {
	if depth > maxDepth {
		memo.cuts++
		return 1
	}
	t = Resolve(t)
	switch t.(type) {
	case *Struct, *Union:
	default:
		return objectBitsOf(t, memo, depth)
	}
	if n, ok := memo.getAt(t, depth); ok {
		return n
	}
	cuts := memo.cuts
	return memo.putAt(t, objectBitsOf(t, memo, depth), depth, cuts)
}

func objectBitsOf(t Type, memo *typeMemo[Type, int64], depth int) int64 {
	switch t := t.(type) {
	case *UnpackedArray:
		e := objectBitsIn(t.Elem, memo, depth+1)
		n := int64(t.Range.Size())
		if e < 0 || n > 0 && e > maxObjectBits/n {
			return -1
		}
		return e * n
	case *Struct, *Union:
		var members []Member
		union := false
		if st, ok := t.(*Struct); ok && !st.Packed {
			members = st.Members
		} else if un, ok := t.(*Union); ok && !un.Packed {
			members, union = un.Members, true
		} else {
			break
		}
		var total int64
		for _, m := range members {
			n := objectBitsIn(m.Type, memo, depth+1)
			if n < 0 {
				return -1
			}
			if union {
				total = max(total, n)
			} else {
				total += n
			}
			if total > maxObjectBits {
				return -1
			}
		}
		return max(total, 1)
	}
	if w, ok := bitsAt(t, maxBitCount, 0); ok && w > 0 {
		return int64(w)
	}
	return 1
}

// maxConstElems bounds the values one aggregate constant stands for,
// counting through nested arrays and structs (see constTooLarge). A value
// given to many elements is held once (see Const.Elems), so this bounds the
// time of what walks every element (comparing, hashing, a foreach), not
// memory. It is maxElems, the size of array LRM 7.4.2 asks a tool to allow
// and the most values one assignment pattern may give. One over it is
// reported as a limit of this tool and has no value.
const maxConstElems = maxElems

// maxConstDense bounds the values constant evaluation builds one by one: a
// slice, a concatenation, an array method's result, a bit-stream cast, a
// "new[n]", the objects it makes, and a compact array written out element by
// element. Each is one Const. A variable whose type has at most this many
// values holds no more than its type has (and its arrays) however it is
// written, a dynamic array or queue counting as one value, bounded where it
// is made. In one of fixed size with more, what is written out or copied
// counts against this bound for the whole evaluation (see interp.draw), so
// that many writes into many large tables cannot add up past it. One over it
// is reported as a limit of this tool and has no value.
const maxConstDense = 1 << 20

// Integral is a built-in integral type: bit, logic, reg, byte, shortint, int,
// longint, integer or time (LRM 6.11). A bit, logic or reg may carry a packed
// range, making it a vector; the other types never do.
type Integral struct {
	Base     Base
	Signed   bool
	HasRange bool
	Range    Range
}

// NewIntegral returns the built-in type with the signedness the keyword implies.
func NewIntegral(b Base) *Integral { return &Integral{Base: b, Signed: b.defaultSigned()} }

// Vector returns a bit, logic or reg vector. It returns Invalid for any other
// base or for an absurd size.
func Vector(b Base, signed bool, r Range) Type {
	if !b.vector() || r.Size() > maxWidth && !r.open() || r.Size() < 1 {
		return Invalid
	}
	if r.Right == 0 && r.Left >= 0 && r.Left < len(vectors) {
		return &vectors[r.Left][b-BaseBit][boolIndex(signed)]
	}
	return &Integral{Base: b, Signed: signed, HasRange: true, Range: r}
}

// vectors are the "[N:0]" types of up to 128 bits, made once: every operator
// of an expression has a type, and allocating each was a large part of
// elaborating a big design. A Type is never changed once made.
var vectors = func() (v [128][3][2]Integral) {
	for left := range v {
		for i, base := range []Base{BaseBit, BaseLogic, BaseReg} {
			for j, signed := range []bool{false, true} {
				v[left][i][j] = Integral{Base: base, Signed: signed, HasRange: true, Range: Range{Left: left}}
			}
		}
	}
	return v
}()

func boolIndex(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Width is the number of bits.
func (t *Integral) Width() int {
	if t.HasRange {
		return t.Range.Size()
	}
	return t.Base.atomWidth()
}

// FourState reports whether the type can hold x and z.
func (t *Integral) FourState() bool { return t.Base.fourState() }

func (t *Integral) isType() {}

func (t *Integral) String() string {
	s := t.Base.String()
	if t.Signed != t.Base.defaultSigned() {
		if t.Signed {
			s += " signed"
		} else {
			s += " unsigned"
		}
	}
	if t.HasRange {
		s += " " + t.Range.String()
	}
	return s
}

// RealKind picks among the real types.
type RealKind uint8

const (
	KindReal RealKind = iota
	KindShortreal
	KindRealtime
)

// Real is real, shortreal or realtime (LRM 6.12).
type Real struct{ Kind RealKind }

func (t *Real) isType() {}

// Bits is 64 for real and realtime and 32 for shortreal.
func (t *Real) Bits() int {
	if t.Kind == KindShortreal {
		return 32
	}
	return 64
}

func (t *Real) String() string { return [...]string{"real", "shortreal", "realtime"}[t.Kind%3] }

type simple struct{ name string }

func (t *simple) isType()        {}
func (t *simple) String() string { return t.name }

// The types with no parameters. Each is a singleton, compared by identity.
var (
	String  Type = &simple{"string"}
	Chandle Type = &simple{"chandle"}
	Event   Type = &simple{"event"}
	Void    Type = &simple{"void"}
	// Null is the type of the null literal (LRM 6.13, 8.4): assignable to a
	// class handle, chandle, event or virtual interface.
	Null Type = &simple{"null"}
	// Invalid stands for a type that could not be resolved. Every relation
	// involving it answers "no", so one error does not cascade.
	Invalid Type = &simple{"<invalid>"}
)

// IsInvalid reports whether t is Invalid (or nil).
func IsInvalid(t Type) bool { return t == nil || t == Invalid || t == unfollowed }

// TypeParam is a type parameter ("parameter type T = int"): a type that is
// not known until the design is elaborated. It matches only itself.
type TypeParam struct {
	Name    string
	Default Type // nil if none

	sym *Symbol // the parameter, whose value an Env may give
}

// isTypeParam reports whether t is a type parameter whose type is not known
// where it is used: inside a class (whose specialisations are not elaborated),
// or a module outside an instance. Each specialisation may give it a different
// type, so no assignment or cast to or from it is reported.
func isTypeParam(t Type) bool {
	_, ok := t.(*TypeParam)
	return ok
}

func (t *TypeParam) isType()        {}
func (t *TypeParam) String() string { return t.Name }

// Alias is a typedef: a name for another type that matches it (LRM 6.18).
type Alias struct {
	Name   string
	Target Type
}

func (t *Alias) isType()        {}
func (t *Alias) String() string { return t.Name }

// Resolve strips typedef aliases. A chain of aliases ends at a real type; a
// cycle (which a bad program can produce) ends at Invalid.
func Resolve(t Type) Type {
	for i := 0; i < 1000; i++ {
		a, ok := t.(*Alias)
		if !ok {
			if t == nil {
				return Invalid
			}
			return t
		}
		t = a.Target
	}
	return Invalid
}

// PackedArray is a packed dimension over a packed element type, such as the
// outer [3:0] of "logic [3:0][7:0]" (LRM 7.4.1).
type PackedArray struct {
	Elem  Type
	Range Range
}

func (t *PackedArray) isType() {}

func (t *PackedArray) String() string { return t.Elem.String() + " " + t.Range.String() }

// UnpackedArray is a fixed-size unpacked array (LRM 7.4.2).
type UnpackedArray struct {
	Elem  Type
	Range Range
}

func (t *UnpackedArray) isType()        {}
func (t *UnpackedArray) String() string { return t.Elem.String() + " " + t.Range.String() }

// DynamicArray is "T name[]" (LRM 7.5).
type DynamicArray struct{ Elem Type }

func (t *DynamicArray) isType()        {}
func (t *DynamicArray) String() string { return t.Elem.String() + " []" }

// Queue is "T name[$]" or "T name[$:N]" (LRM 7.10). Bound is -1 when unbounded.
type Queue struct {
	Elem  Type
	Bound int
}

func (t *Queue) isType() {}
func (t *Queue) String() string {
	if t.Bound >= 0 {
		return fmt.Sprintf("%s [$:%d]", t.Elem, t.Bound)
	}
	return t.Elem.String() + " [$]"
}

// AssocArray is "T name[K]" (LRM 7.8). Index is nil for the wildcard "[*]".
type AssocArray struct {
	Elem  Type
	Index Type
}

func (t *AssocArray) isType() {}
func (t *AssocArray) String() string {
	if t.Index == nil {
		return t.Elem.String() + " [*]"
	}
	return fmt.Sprintf("%s [%s]", t.Elem, t.Index)
}

// Member is a field of a struct or union.
type Member struct {
	Name string
	Type Type
}

// Struct is a struct type (LRM 7.2). A packed struct is an integral type whose
// members are packed.
type Struct struct {
	Name    string // typedef name, if any, for printing
	Packed  bool
	Signed  bool
	Members []Member
	decl    ast.Node      // the declaration, for sameDeclaration
	owner   *instancePath // the instance a type declared in it was reached through (LRM 6.22.1)
	fp      fingerprintMemo
}

func (t *Struct) isType() {}
func (t *Struct) String() string {
	return aggregateString("struct", t.Name, t.Packed, t.Signed, false, t.Members)
}

// Union is a union type (LRM 7.3).
type Union struct {
	Name    string
	Packed  bool
	Signed  bool
	Tagged  bool
	Members []Member
	decl    ast.Node
	owner   *instancePath // see Struct
	fp      fingerprintMemo
}

func (t *Union) isType() {}
func (t *Union) String() string {
	return aggregateString("union", t.Name, t.Packed, t.Signed, t.Tagged, t.Members)
}

func aggregateString(kw, name string, packed, signed, tagged bool, members []Member) string {
	if name != "" {
		return name
	}
	var sb strings.Builder
	sb.WriteString(kw)
	if tagged {
		sb.WriteString(" tagged")
	}
	if packed {
		sb.WriteString(" packed")
	}
	if signed {
		sb.WriteString(" signed")
	}
	sb.WriteString(" {")
	for i, m := range members {
		if i > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(m.Type.String() + " " + m.Name + ";")
	}
	sb.WriteString("}")
	return sb.String()
}

// EnumMember is a named constant of an enum.
type EnumMember struct {
	Name  string
	Value svint.Value
	// Unknown is set if the value cannot be worked out, or if it is an increment
	// of one that cannot (LRM 6.19). Value is then all x, which a value that is
	// known may be too.
	Unknown bool
}

// Enum is an enumerated type (LRM 6.19). Base is its integral base type.
type Enum struct {
	Name    string
	Base    Type
	Members []EnumMember
	decl    ast.Node
	owner   *instancePath // see Struct
	fp      fingerprintMemo
	// index is where each member is in Members, for an enum of many.
	index map[nameKey]int
}

// indexedEnum is how many members an enum has when looking through them for a
// name costs more than an index: each may be made of the one before it.
const indexedEnum = 16

// add adds a member. Only what builds the type calls it.
func (t *Enum) add(m EnumMember) {
	t.Members = append(t.Members, m)
	switch n := len(t.Members); {
	case n < indexedEnum:
		return
	case n == indexedEnum:
		t.index = map[nameKey]int{}
		for i := n - 1; i >= 0; i-- {
			t.index[key(t.Members[i].Name)] = i
		}
	default:
		if k := key(m.Name); !t.has(k) {
			t.index[k] = n - 1
		}
	}
}

func (t *Enum) has(k nameKey) bool { _, ok := t.index[k]; return ok }

// member is the first member called name.
func (t *Enum) member(name string) (*EnumMember, bool) {
	if t.index != nil {
		i, ok := t.index[key(name)]
		if !ok {
			return nil, false
		}
		return &t.Members[i], true
	}
	for i := range t.Members {
		if ident.Same(t.Members[i].Name, name) {
			return &t.Members[i], true
		}
	}
	return nil, false
}

func (t *Enum) isType() {}
func (t *Enum) String() string {
	if t.Name != "" {
		return t.Name
	}
	names := make([]string, len(t.Members))
	for i, m := range t.Members {
		names[i] = m.Name
	}
	return "enum {" + strings.Join(names, ", ") + "}"
}

// Class is a class type (LRM 8). Super is the base class, or nil; following
// it always ends, as a class on a cycle of bases (an error, LRM 8.13) has none.
type Class struct {
	Name  string
	Super *Class
	// Interfaces are the interface classes the class implements, or that an
	// interface class extends beyond its first (LRM 8.26).
	Interfaces []*Class
	// OpenBase is set for "class c #(type BASE) extends BASE" (LRM 8.25):
	// the base is a type parameter, so what the class derives from depends
	// on the specialization and Super is nil.
	OpenBase bool

	// Generic, scope, params and types describe a specialization of a
	// parameterized class (LRM 8.25): Generic is the declared class, scope its
	// scope, and params and types the values of all its parameters, for the
	// environment its members are typed in. They are set once, when the
	// specialization is made, and never changed. A class that is not a
	// specialization has none, and matches every specialization of itself.
	//
	// A class declared inside another with parameters, or in a design element,
	// is one of its own for each specialization or instance of that (LRM 8.23,
	// 8.25), so the values of the parameters and genvars around it that it
	// needs are among them (Model.around), whether or not it has parameters
	// itself. lacks holds those that had none where it was named.
	Generic *Class
	scope   *Scope
	params  map[*Symbol]Const
	types   map[*Symbol]Type
	lacks   map[*Symbol]bool
	// memo holds the types found for members of a specialization that lacks
	// nothing, by *Symbol: they are the same whoever asks (see binder.typeIn).
	memo *sync.Map

	// Elem is the type a "mailbox #(T)" carries, nil for an untyped one (LRM 15.4).
	Elem Type
}

// declared is the class a specialization was made from, or t itself.
func (t *Class) declared() *Class {
	if t.Generic != nil {
		return t.Generic
	}
	return t
}

// specialized reports whether t is a specialization, with values of its own.
func (t *Class) specialized() bool { return len(t.params)+len(t.types)+len(t.lacks) > 0 }

// remember lets t, a specialization just made, keep the types of its members.
func (t *Class) remember() {
	t.memo = nil
	if len(t.lacks) == 0 {
		t.memo = new(sync.Map)
	}
}

// Specialization is the values that the specialization t gives the parameters of
// its class, and to those around the class that it needs; nils if t is not one.
// They must not be changed.
func (t *Class) Specialization() (params map[*Symbol]Const, types map[*Symbol]Type, lacks map[*Symbol]bool) {
	return t.params, t.types, t.lacks
}

// sameClass reports whether a and b are one class: the same declaration, and
// the same specialization unless one of them is not known to be any (LRM 8.25).
func sameClass(a, b *Class) bool { return sameClassIn(a, b, &matching{}) }

func sameClassIn(a, b *Class, m *matching) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || a.declared() != b.declared() {
		return false
	}
	if a.Generic == nil || b.Generic == nil {
		return !m.exact || a.Generic == b.Generic
	}
	return sameSpecialization(a, b, m)
}

// sameSpecialization reports whether two specializations of one class have the
// same parameters (LRM 8.25): each type parameter matching types (LRM 6.22.1),
// each value parameter the same value, converted to the parameter's type when
// it is made. How they are printed says nothing: two enums declared apart can
// print alike, and two values of one parameter can print differently. A value
// from around the class that one of them lacks tells them apart no more than a
// class that is no specialization does.
func sameSpecialization(a, b *Class, m *matching) bool {
	if m.exact && !maps.Equal(a.lacks, b.lacks) {
		return false
	}
	if (a.Elem == nil) != (b.Elem == nil) {
		return false
	}
	if len(a.lacks)+len(b.lacks) == 0 && (len(a.params) != len(b.params) || len(a.types) != len(b.types)) {
		return false
	}
	if a.Elem != nil && !matchesIn(a.Elem, b.Elem, m) {
		return false
	}
	for sym, v := range a.params {
		w, ok := b.params[sym]
		if (!ok || !v.Identical(w)) && !b.lacks[sym] {
			return false
		}
	}
	for sym, t := range a.types {
		u, ok := b.types[sym]
		if (!ok || !sameArgument(t, u, m)) && !b.lacks[sym] {
			return false
		}
	}
	return true
}

// sameArgument is Matches for the type a specialization is given, except that a
// class that is not a specialization (a default such as "box #(K)", which is
// worked out without K's value) is the same only as another such: standing for any
// specialization is right for a handle, but here it would make every value
// of the default one, and pair#(int) the same type as pair#(int, box#(byte)).
func sameArgument(t, u Type, m *matching) bool {
	a, ok := Resolve(t).(*Class)
	b, ok2 := Resolve(u).(*Class)
	if !ok || !ok2 {
		return matchesIn(t, u, m)
	}
	if a.declared() != b.declared() || (a.Generic == nil) != (b.Generic == nil) {
		return false
	}
	return a.Generic == nil || sameSpecialization(a, b, m)
}

// ClassDifference says how the classes from and to, which are not the same but
// print alike, differ: ": the w around it is 3, not 2" of a class that two
// instances of a module with a parameter w declare, each of which has one of
// its own (LRM 8.25). It is "" of other types, and where that is not the
// difference.
func ClassDifference(from, to Type) string {
	a, ok := Resolve(from).(*Class)
	b, ok2 := Resolve(to).(*Class)
	if !ok || !ok2 || a.declared() != b.declared() || a.String() != b.String() {
		return ""
	}
	say := ""
	tell := func(p *Symbol, x, y string) {
		if s := fmt.Sprintf(": the %s around it is %s, not %s", p.Name, x, y); p.Scope != a.scope && x != y && (say == "" || s < say) {
			say = s
		}
	}
	for p, v := range a.params {
		if w, ok := b.params[p]; ok {
			tell(p, v.String(), w.String())
		}
	}
	for p, t := range a.types {
		if u, ok := b.types[p]; ok {
			tell(p, t.String(), u.String())
		}
	}
	return say
}

func (t *Class) isType() {}
func (t *Class) String() string {
	if t.Elem != nil {
		return t.Name + "#(" + t.Elem.String() + ")"
	}
	var parts []string
	for p, v := range t.params {
		if p.Scope == t.scope {
			parts = append(parts, p.Name+"="+v.String())
		}
	}
	for p, u := range t.types {
		if p.Scope == t.scope && p.Kind == SymTypeParam {
			parts = append(parts, p.Name+"="+u.String())
		}
	}
	if len(parts) == 0 {
		return t.Name
	}
	sort.Strings(parts)
	return t.Name + "#(" + strings.Join(parts, ",") + ")"
}

// DerivesFrom reports whether t is base, inherits from it or implements it,
// directly or not: a handle of t can be assigned to a variable of base.
func (t *Class) DerivesFrom(base *Class) bool {
	if t == nil {
		return false
	}
	seen := map[*Class]bool{}
	todo := []*Class{t}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if sameClass(c, base) {
			return true
		}
		if c == nil || seen[c] {
			continue
		}
		seen[c] = true
		todo = append(todo, c.Super)
		todo = append(todo, c.Interfaces...)
	}
	return false
}

// openAncestry reports whether t, or a class it derives from, has a base that
// is a type parameter: it may then derive from any class.
func (t *Class) openAncestry() bool {
	for c, n := t, 0; c != nil && n < 1000; c, n = c.Super, n+1 {
		if c.OpenBase {
			return true
		}
	}
	return false
}

// VirtualInterface is "virtual Interface[.Modport]" (LRM 25.9).
type VirtualInterface struct {
	Interface string
	Modport   string

	// params and types are the values of the "#(...)" the type was written
	// with (see virtualInterface); never changed once made. partial is set
	// when some of them could not be worked out, and then they are empty.
	params  map[*Symbol]Const
	types   map[*Symbol]Type
	partial bool
	// written is set for "virtual bus", which has the defaults of what it is
	// given no value for, and not for a port, whose instance is not known here.
	written bool
}

// Overrides is the parameter values the "#(...)" of the type gives, by the
// interface's parameter symbols: ok is false if they could not all be worked
// out. The maps are copies.
func (t *VirtualInterface) Overrides() (params map[*Symbol]Const, types map[*Symbol]Type, ok bool) {
	if t.partial {
		return nil, nil, false
	}
	params = make(map[*Symbol]Const, len(t.params))
	for k, v := range t.params {
		params[k] = v
	}
	types = make(map[*Symbol]Type, len(t.types))
	for k, v := range t.types {
		types[k] = v
	}
	return params, types, true
}

func (t *VirtualInterface) isType() {}
func (t *VirtualInterface) String() string {
	if t.Modport != "" {
		return "virtual " + t.Interface + "." + t.Modport
	}
	return "virtual " + t.Interface
}

// ---- classification (LRM 6.11) ----

// IsIntegral reports whether t is an integral type: a built-in integral type,
// a packed array or packed struct or union, or an enum (LRM 6.11.1).
func IsIntegral(t Type) bool {
	switch t := Resolve(t).(type) {
	case *Integral, *Enum:
		return true
	case *PackedArray:
		return true
	case *Struct:
		return t.Packed
	case *Union:
		return t.Packed
	}
	return false
}

// IsNumeric reports whether t is integral or real.
func IsNumeric(t Type) bool {
	if _, ok := Resolve(t).(*Real); ok {
		return true
	}
	return IsIntegral(t)
}

// IsReal reports whether t is real, shortreal or realtime.
func IsReal(t Type) bool { _, ok := Resolve(t).(*Real); return ok }

// IsSigned reports whether an integral type is signed. An enum takes its base
// type's signedness; a packed array its element's.
func IsSigned(t Type) bool {
	switch t := Resolve(t).(type) {
	case *Integral:
		return t.Signed
	case *Enum:
		return IsSigned(t.Base)
	case *PackedArray:
		return IsSigned(t.Elem)
	case *Struct:
		return t.Packed && t.Signed
	case *Union:
		return t.Packed && t.Signed
	}
	return false
}

// IsFourState reports whether an integral type can hold x and z.
func IsFourState(t Type) bool {
	var memo typeMemo[Type, bool]
	return fourStateIn(t, &memo)
}

func fourStateIn(t Type, memo *typeMemo[Type, bool]) bool {
	var members []Member
	switch t := Resolve(t).(type) {
	case *Integral:
		return t.FourState()
	case *Enum:
		return fourStateIn(t.Base, memo)
	case *PackedArray:
		return fourStateIn(t.Elem, memo)
	case *Struct:
		if !t.Packed {
			return false
		}
		members = t.Members
	case *Union:
		if !t.Packed {
			return false
		}
		members = t.Members
	default:
		return false
	}
	if r, ok := memo.get(t); ok {
		return r
	}
	for _, m := range members {
		if fourStateIn(m.Type, memo) {
			return memo.put(t, true)
		}
	}
	return memo.put(t, false)
}

// Bits is the static size of t in bits, as $bits (LRM 20.6.2) reports it. It
// fails for types with no static size: strings, classes, dynamic arrays,
// queues, associative arrays, chandles, events, void.
// The size is at most maxWidth, the widest value svint holds, so that a
// caller may make a value of it.
func Bits(t Type) (int, bool) { return bitsAt(t, maxWidth, 0) }

// bitCount is Bits up to maxBitCount, for an unpacked array whose bits no
// vector could hold: 2^24 bytes are 2^27 bits.
func bitCount(t Type) (int, bool) { return bitsAt(t, maxBitCount, 0) }

// maxBitCount bounds a count of bits that is only counted, never made into a
// value: the largest 32-bit integer, the type $bits returns (LRM 20.6.2).
const maxBitCount = math.MaxInt32

// bitsAt is Bits at a depth of types within types, failing over limit bits: a
// type that contains itself, which is an error, has no size.
func bitsAt(t Type, limit, depth int) (int, bool) {
	var memo typeMemo[Type, sized]
	return bitsIn(t, limit, depth, &memo)
}

// sized is a size in bits worked out for a type, or the failure to.
type sized struct {
	n  int
	ok bool
}

func bitsIn(t Type, limit, depth int, memo *typeMemo[Type, sized]) (int, bool) {
	if depth > maxDepth {
		return 0, false
	}
	switch t := Resolve(t).(type) {
	case *Integral:
		return t.Width(), !t.Range.open()
	case *Real:
		return t.Bits(), true
	case *Enum:
		return bitsIn(t.Base, limit, depth+1, memo)
	case *PackedArray:
		return times(t.Range, t.Elem, limit, depth+1, memo)
	case *UnpackedArray:
		return times(t.Range, t.Elem, limit, depth+1, memo)
	case *Struct, *Union:
		if r, ok := memo.get(t); ok {
			return r.n, r.ok
		}
		r := memo.put(t, aggregateBits(t, limit, depth, memo))
		return r.n, r.ok
	}
	return 0, false
}

// aggregateBits is bitsIn of a struct or union: its members summed, or its
// widest, without overflow.
func aggregateBits(t Type, limit, depth int, memo *typeMemo[Type, sized]) sized {
	switch t := t.(type) {
	case *Struct:
		total := 0
		for _, m := range t.Members {
			n, ok := bitsIn(m.Type, limit, depth+1, memo)
			if !ok || n > limit-total {
				return sized{}
			}
			total += n
		}
		return sized{total, true}
	case *Union:
		widest := 0
		for _, m := range t.Members {
			if t.Tagged && t.Packed && Resolve(m.Type) == Void {
				continue // only the tag is significant (LRM 7.3.2)
			}
			n, ok := bitsIn(m.Type, limit, depth+1, memo)
			if !ok {
				return sized{}
			}
			widest = max(widest, n)
		}
		if t.Tagged && t.Packed {
			// A packed tagged union is its tag, left-justified, plus the widest
			// member; the tag has the fewest bits that code every member name
			// (LRM 7.3.2), none for a single member.
			tag := 0
			for 1<<tag < len(t.Members) {
				tag++
			}
			if widest > limit-tag {
				return sized{}
			}
			widest += tag
		}
		return sized{widest, widest <= limit}
	}
	return sized{}
}

func times(r Range, elem Type, limit, depth int, memo *typeMemo[Type, sized]) (int, bool) {
	b, ok := bitsIn(elem, limit, depth, memo)
	n := r.Size()
	if !ok || r.open() || n < 1 || b > limit/n {
		return 0, false
	}
	return n * b, true
}

// ---- type relations (LRM 6.22) ----

// Matches reports whether a and b are matching types (LRM 6.22.1): the same
// type, ignoring typedef aliases. Built-in types match when they name the same
// type with the same signing and range (reg is a synonym of logic, and int
// matches int signed). Declared structs, unions, enums and classes match only
// themselves.
func Matches(a, b Type) bool {
	return matchesIn(a, b, &matching{})
}

// Identical reports whether nothing that is worked out with a can come out
// differently with b, so that an answer or a finding for one holds for the
// other. Matches does not say that: it takes a class that is not a
// specialization for any, and a virtual interface for one with other parameter
// values, of which "vif.d" has another width (LRM 8.25, 25.9). Two types that
// match may be told apart here, at any depth, never the other way round.
func Identical(a, b Type) bool {
	return sameArgument(a, b, &matching{exact: true})
}

// matching is one comparison of two types: the pairs of aggregates compared so
// far, and whether it is Identical's.
type matching struct {
	typeMemo[[2]Type, bool]
	exact bool
}

func matchesIn(a, b Type, m *matching) bool {
	a, b = Resolve(a), Resolve(b)
	if IsInvalid(a) || IsInvalid(b) {
		return false
	}
	if a == b {
		return true
	}
	switch a := a.(type) {
	case *Class:
		b, ok := b.(*Class)
		return ok && sameClassIn(a, b, m)
	case *Integral:
		b, ok := b.(*Integral)
		if !ok {
			return false
		}
		if a.HasRange != b.HasRange {
			return atomMatchesVector(a, b)
		}
		return canonBase(a.Base) == canonBase(b.Base) && a.Signed == b.Signed &&
			(!a.HasRange || a.Range == b.Range)
	case *Real:
		b, ok := b.(*Real)
		// LRM 6.12 makes realtime synonymous with real. Preserve the
		// spelling for Identical because $typename can distinguish them.
		return ok && (a.Kind == b.Kind || !m.exact && a.Bits() == b.Bits())
	case *PackedArray:
		b, ok := b.(*PackedArray)
		return ok && a.Range == b.Range && matchesIn(a.Elem, b.Elem, m)
	case *UnpackedArray:
		b, ok := b.(*UnpackedArray)
		return ok && a.Range == b.Range && matchesIn(a.Elem, b.Elem, m)
	case *DynamicArray:
		b, ok := b.(*DynamicArray)
		return ok && matchesIn(a.Elem, b.Elem, m)
	case *Queue:
		b, ok := b.(*Queue)
		// Only fixed-size arrays must agree on bounds (LRM 6.22.1 f).
		// Identical keeps queue limits because writes can discard elements
		// past the bound (LRM 7.10.5).
		return ok && (!m.exact || a.Bound == b.Bound) && matchesIn(a.Elem, b.Elem, m)
	case *AssocArray:
		b, ok := b.(*AssocArray)
		return ok && matchesIn(a.Elem, b.Elem, m) && ((a.Index == nil && b.Index == nil) || (a.Index != nil && b.Index != nil && matchesIn(a.Index, b.Index, m)))
	case *VirtualInterface:
		b, ok := b.(*VirtualInterface)
		// The parameter values are only compared by Identical: matching stays
		// by name.
		return ok && ident.Same(a.Interface, b.Interface) && ident.Same(a.Modport, b.Modport) && (!m.exact || sameOverrides(a, b, m))
	case *Struct:
		b, ok := b.(*Struct)
		return ok && sameDeclaration(a.decl, b.decl, a.Name) && sameInstance(a.owner, b.owner) && a.Packed == b.Packed && a.Signed == b.Signed && membersMatchIn(a, b, a.Members, b.Members, m)
	case *Union:
		b, ok := b.(*Union)
		return ok && sameDeclaration(a.decl, b.decl, a.Name) && sameInstance(a.owner, b.owner) && a.Packed == b.Packed && a.Signed == b.Signed && a.Tagged == b.Tagged && membersMatchIn(a, b, a.Members, b.Members, m)
	case *Enum:
		b, ok := b.(*Enum)
		if !ok || !sameDeclaration(a.decl, b.decl, a.Name) || !sameInstance(a.owner, b.owner) || !matchesIn(a.Base, b.Base, m) || len(a.Members) != len(b.Members) {
			return false
		}
		for i := range a.Members {
			if !ident.Same(a.Members[i].Name, b.Members[i].Name) || !svint.Identical(a.Members[i].Value, b.Members[i].Value) {
				return false
			}
		}
		return true
	}
	return false
}

// sameOverrides reports whether two virtual interface types of one interface
// were written with the same parameter values. One written with the value the
// other has by default is told apart from it.
func sameOverrides(a, b *VirtualInterface, m *matching) bool {
	return a.partial == b.partial &&
		maps.EqualFunc(a.params, b.params, Const.Identical) &&
		maps.EqualFunc(a.types, b.types, func(t, u Type) bool { return sameArgument(t, u, m) })
}

// sameDeclaration reports whether two struct, union or enum types come from
// one declaration. Each instance resolves its types afresh, so a type declared
// once (in $unit, a package or a module) can be built more than once; copies
// that also agree member by member are the same type (LRM 6.22.1). name is that of
// a: without one, each variable of "enum {A, B} x, y;" has a copy of the node, and
// they are of one type if one statement declares them (LRM 6.22.1 c).
func sameDeclaration(a, b ast.Node, name string) bool {
	return a != nil && (a == b || name == "" && b != nil && statementOf(a) == statementOf(b))
}

// statementOf tells the statement that declares the anonymous type n from any other,
// also one at the same position in a macro or a file included twice.
func statementOf(n ast.Node) *ast.Position {
	var first, origin *ast.Position
	switch n := n.(type) {
	case *ast.Struct:
		first, origin = &n.Position, n.Origin
	case *ast.Union:
		first, origin = &n.Position, n.Origin
	case *ast.Enum:
		first, origin = &n.Position, n.Origin
	}
	if origin != nil {
		return origin
	}
	return first
}

func membersMatch(a, b []Member, m *matching) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !ident.Same(a[i].Name, b[i].Name) || !matchesIn(a[i].Type, b[i].Type, m) {
			return false
		}
	}
	return true
}

// membersMatchIn is membersMatch for the members of aggregates ta and tb, kept
// in m: a pair of copies of one struct is compared once.
func membersMatchIn(ta, tb Type, a, b []Member, m *matching) bool {
	k := [2]Type{ta, tb}
	if r, ok := m.get(k); ok {
		return r
	}
	return m.put(k, membersMatch(a, b, m))
}

// canonBase folds reg into logic, its synonym.
func canonBase(b Base) Base {
	if b == BaseReg {
		return BaseLogic
	}
	return b
}

// atomMatchesVector reports whether one of a and b is a type with a
// predefined width (byte, shortint, int, longint, integer, time) and the other
// a vector of the same width, state count and sign, ranged [width-1:0] (LRM
// 6.22.1 rule e): "bit signed [7:0]" matches byte, "bit signed [0:7]" does not.
func atomMatchesVector(a, b *Integral) bool {
	if b.HasRange {
		a, b = b, a
	}
	// Now a is the vector and b the type without a range.
	if !a.HasRange || b.HasRange || b.Base.vector() {
		return false
	}
	w := b.Base.atomWidth()
	return a.Base.fourState() == b.Base.fourState() && a.Signed == b.Signed &&
		a.Range.Left == w-1 && a.Range.Right == 0
}

// packedLike reports whether t takes part in the packed-equivalence rule: the
// built-in integral types and packed arrays, structs and unions, but not enums.
func packedLike(t Type) bool {
	switch t := t.(type) {
	case *Integral, *PackedArray:
		return true
	case *Struct:
		return t.Packed
	case *Union:
		return t.Packed
	}
	return false
}

// Equivalent reports whether a and b are equivalent types (LRM 6.22.2):
// matching types, packed integral types of the same width, signedness and
// state-ness, or unpacked arrays of equivalent elements with the same shape.
func Equivalent(a, b Type) bool {
	a, b = Resolve(a), Resolve(b)
	if IsInvalid(a) || IsInvalid(b) {
		return false
	}
	if Matches(a, b) {
		return true
	}
	if packedLike(a) && packedLike(b) {
		wa, okA := Bits(a)
		wb, okB := Bits(b)
		same := okA && okB && wa == wb || (!okA || !okB) && (openSize(a) || openSize(b))
		return same && IsSigned(a) == IsSigned(b) && IsFourState(a) == IsFourState(b)
	}
	switch a := a.(type) {
	case *UnpackedArray:
		b, ok := b.(*UnpackedArray)
		return ok && !sizesDiffer(a, b) && Equivalent(a.Elem, b.Elem)
	case *DynamicArray:
		b, ok := b.(*DynamicArray)
		return ok && Equivalent(a.Elem, b.Elem)
	case *Queue:
		b, ok := b.(*Queue)
		return ok && Equivalent(a.Elem, b.Elem) // LRM 6.22.2 e
	case *AssocArray:
		b, ok := b.(*AssocArray)
		return ok && Equivalent(a.Elem, b.Elem) && ((a.Index == nil && b.Index == nil) || (a.Index != nil && b.Index != nil && Equivalent(a.Index, b.Index)))
	}
	return false
}

// Compat is how readily a value of one type converts to another.
type Compat uint8

const (
	// Incompatible: no conversion exists.
	Incompatible Compat = iota
	// CastRequired: legal only through an explicit cast (or $cast).
	CastRequired
	// Assignable: an assignment converts implicitly.
	Assignable
)

func (c Compat) String() string {
	return [...]string{"incompatible", "cast required", "assignable"}[c%3]
}

// Assignment reports how a value of type src converts to type dst in an
// assignment (LRM 6.22.3): numeric types convert freely among themselves
// except into an enum, which needs a cast; a class handle converts to its base
// classes and a base handle needs a cast to a derived one; arrays assign when
// their elements are equivalent; other types need an equivalent type.
func Assignment(dst, src Type) Compat {
	dst, src = Resolve(dst), Resolve(src)
	if IsInvalid(dst) || IsInvalid(src) || dst == Void || src == Void {
		return Incompatible
	}
	if isTypeParam(dst) || isTypeParam(src) {
		return Assignable // the type a parameter takes is not known; see isTypeParam
	}
	if Equivalent(dst, src) {
		return Assignable
	}
	switch d := dst.(type) {
	case *Enum:
		if IsIntegral(src) {
			return CastRequired
		}
	case *Integral, *PackedArray, *Real:
		if IsNumeric(src) {
			return Assignable
		}
		if src == String {
			return CastRequired
		}
	case *Struct:
		if d.Packed && IsNumeric(src) {
			return Assignable
		}
	case *Union:
		if d.Packed && IsNumeric(src) {
			return Assignable
		}
	}
	switch {
	case dst == String:
		// A string literal converts by itself; any other integral value needs a
		// cast (LRM 6.16). AssignmentOf has the literal.
		if IsIntegral(src) {
			return CastRequired
		}
	case dst == Chandle || dst == Event:
		if src == Null {
			return Assignable
		}
	}
	switch d := dst.(type) {
	case *Class:
		if src == Null {
			return Assignable
		}
		if s, ok := src.(*Class); ok {
			switch {
			case s.DerivesFrom(d):
				return Assignable
			case d.DerivesFrom(s):
				return CastRequired
			case s.openAncestry():
				// Its base is a type parameter: like a type parameter itself,
				// what it derives from is not known (see isTypeParam).
				return Assignable
			}
		}
	case *VirtualInterface:
		if src == Null {
			return Assignable
		}
		// An instance, or a virtual interface, of the interface as a whole
		// may be assigned to one that selects a modport of it (LRM 25.9).
		if s, ok := src.(*VirtualInterface); ok && sameName(s.Interface, d.Interface) && s.Modport == "" {
			return Assignable
		}
	case *UnpackedArray, *DynamicArray, *Queue:
		if elemEquivalent(elemOf(d), elemOf(src)) && isSequence(src) && !sizesDiffer(d, src) {
			return Assignable
		}
	}
	return Incompatible
}

// sizesDiffer reports whether dst and src are both fixed-size arrays with
// different numbers of elements, which no assignment converts between (LRM
// 7.6). A dynamically sized side is only checked when it has a value.
func sizesDiffer(dst, src Type) bool {
	d, ok1 := dst.(*UnpackedArray)
	s, ok2 := src.(*UnpackedArray)
	return ok1 && ok2 && d.Range.Size() != s.Range.Size() && !d.Range.open() && !s.Range.open()
}

func isSequence(t Type) bool {
	switch t.(type) {
	case *UnpackedArray, *DynamicArray, *Queue:
		return true
	}
	return false
}

func elemOf(t Type) Type {
	switch t := t.(type) {
	case *UnpackedArray:
		return t.Elem
	case *DynamicArray:
		return t.Elem
	case *Queue:
		return t.Elem
	}
	return Invalid
}

func elemEquivalent(a, b Type) bool { return !IsInvalid(a) && !IsInvalid(b) && Equivalent(a, b) }

// Castable reports whether a cast from src to dst is legal (LRM 6.24.1): among
// numeric types and enums freely, between strings and integral types, between
// class handles related by inheritance in either direction, between bit-stream
// types of one size (LRM 6.24.3), and otherwise wherever an assignment is
// legal.
func Castable(dst, src Type) bool {
	dst, src = Resolve(dst), Resolve(src)
	if IsInvalid(dst) || IsInvalid(src) {
		return false
	}
	if isTypeParam(dst) || isTypeParam(src) {
		return true
	}
	if IsNumeric(dst) && IsNumeric(src) {
		return true
	}
	if (dst == String && IsIntegral(src)) || (IsIntegral(dst) && src == String) {
		return true
	}
	if d, ok := dst.(*Class); ok {
		if s, ok := src.(*Class); ok {
			return s.DerivesFrom(d) || d.DerivesFrom(s)
		}
	}
	return Assignment(dst, src) != Incompatible || bitStreamCast(dst, src) || openSize(dst) || openSize(src)
}

// AssignmentOf is Assignment for the value of the expression e of type src: a
// string literal is a string already (LRM 6.16).
func AssignmentOf(dst Type, e ast.Expr, src Type) Compat {
	if c := Assignment(dst, src); c != CastRequired || Resolve(dst) != String || !LiteralString(e) {
		return c
	}
	return Assignable
}
