package sema

import (
	"iter"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// BoundExpr is an expression after name resolution and typing: every node has
// the type the LRM gives it (LRM 11.6, 11.8) and names are resolved to
// symbols. It is built from an ast.Expr by Model.Bind and evaluated by Eval.
// The set of node types is closed.
type BoundExpr interface {
	// Type is the expression's type after width and sign propagation. For an
	// operand in a context-determined position it is already the widened type
	// the surrounding operator uses.
	Type() Type
	// Source is the expression this node was bound from.
	Source() ast.Expr
	bound()
}

type exprInfo struct {
	typ Type
	src ast.Expr
}

func (e *exprInfo) Type() Type       { return e.typ }
func (e *exprInfo) Source() ast.Expr { return e.src }
func (*exprInfo) bound()             {}

// BLiteral is a literal. Kind is the source literal's kind. Value holds an
// integer, unbased unsized ('0 '1 'x 'z; one bit, filled to the node's type on
// evaluation) or string literal's bits, invalid for one longer than any value;
// Real holds a real or time literal; Str holds a string literal's text.
type BLiteral struct {
	exprInfo
	Kind  ast.LiteralKind
	Value svint.Value
	Real  float64
	Str   string
}

// BName is a use of a declared value: a variable, net, port, argument,
// parameter, enum constant, genvar and so on.
type BName struct {
	exprInfo
	Sym *Symbol
	// Via, if set, is the interface instance a hierarchical name reads the
	// parameter Sym through ("bus.W"): it has that instance's value (LRM
	// 25.10), not the default.
	Via *Symbol
	// Hierarchical marks a parameter named through the hierarchy whose value
	// cannot be known from here, so it is not a constant (LRM 6.20.2).
	Hierarchical bool
	// mayInherit marks a name that a base class not known here may declare (see
	// Model.mayInherit), so that Sym may not be what it means.
	mayInherit bool
	// Spec, if set, is the specialization of a class with parameters that
	// "C#(4)::P" reads the member Sym through (LRM 8.25.1): it has that
	// specialization's value, not the default. Sym may be inherited.
	Spec *Class
}

// BTypeRef is a data type used as an operand, as in $bits(T).
type BTypeRef struct {
	exprInfo
	T Type
}

// BUnary is a prefix operator: + - ~ ! and the reductions & | ^ ~& ~| ~^.
type BUnary struct {
	exprInfo
	Op string
	X  BoundExpr
}

// BBinary is an infix operator. For the relational and equality operators the
// type of the node is one bit and OperandType is the common type the operands
// are converted to; for the others OperandType is the node's own type.
type BBinary struct {
	exprInfo
	Op          string
	X, Y        BoundExpr
	OperandType Type
	// XSelf and YSelf are the operands' own types, before the operator and
	// its context converted them (LRM 11.6.1, 11.8.1): what a check on mixed
	// widths or signs needs, which X.Type() and Y.Type() no longer show.
	XSelf, YSelf Type
}

// BCond is "Cond ? Then : Else".
type BCond struct {
	exprInfo
	Cond, Then, Else BoundExpr
}

// BStream is a streaming concatenation "{<< n {a, b}}" (LRM 11.4.14) of
// integral operands, kept so that a constant one can be evaluated. Its type is
// Invalid: it takes its width from where it is assigned, so nothing reports
// a mismatch against it. Slice is the slice size in bits, 1 when none is
// written.
type BStream struct {
	exprInfo
	Left  bool // "<<": slices are taken from the right and reversed
	Slice int
	Elems []BoundExpr
}

// BConcat is "{a, b, ...}".
type BConcat struct {
	exprInfo
	Elems []BoundExpr
	joined
}

// BArrayConcat is an unpacked array concatenation, "{a, b}" assigned to an
// array or queue (LRM 10.10). Spread[i] is set where Elems[i] is itself an
// array whose elements all join the result.
type BArrayConcat struct {
	exprInfo
	Elems  []BoundExpr
	Spread []bool
}

// BReplicate is "{Count{Elems}}".
type BReplicate struct {
	exprInfo
	Count BoundExpr
	Elems []BoundExpr
	// Zero marks a constant count of zero: the replication has no bits, and a
	// concatenation around it ignores it (LRM 11.4.12.1). It is an empty string
	// if it is one of strings (LRM Table 6-9), and has no type otherwise.
	Zero bool
	// over marks a size known to be past any type of this tool, which is why
	// the replication has none.
	over   bool
	joined // empty too if Zero is set
}

// BIndex is a bit select, an array element select or a string index.
type BIndex struct {
	exprInfo
	X, Index BoundExpr
}

// BPartSelect is "X[l:r]", "X[l+:w]" or "X[l-:w]".
type BPartSelect struct {
	exprInfo
	X           BoundExpr
	Kind        ast.RangeKind
	Left, Right BoundExpr
}

// BMember is a field select "X.Field" of a struct, union, class or interface.
type BMember struct {
	exprInfo
	X     BoundExpr
	Field string
	Sym   *Symbol // the class or interface member, or nil for a struct field
}

// BCall is a function call. A system function has Name "$..." and no Sym; a
// user function has Sym; a built-in method ("q.size()") has Method and Recv.
type BCall struct {
	exprInfo
	Name   string
	Sym    *Symbol
	Method string
	Recv   BoundExpr
	Args   []BoundExpr
	// Formals gives, for each entry of Args, the index of the formal argument
	// it is passed to (a named argument need not come in order). It is set for
	// a call of a declared function or task.
	Formals []int
	// later, if set, are the arguments still to be bound (see
	// binder.mayBeLeftOut).
	later *laterActuals
	// With is an array method's "with (expr)" clause, bound with Iter (the
	// iterator, "item" or the name the call gives) and IterIndex (its
	// "item.index") in scope (LRM 7.12.4). Nil without a clause.
	With      BoundExpr
	Iter      *Symbol
	IterIndex *Symbol
	// Spec, if set, is the specialization of a class with parameters that the
	// method Sym is called through, "C#(4)::f(1)" (LRM 8.25.1).
	Spec *Class
}

// laterActuals are the actual arguments of a call written in scope in, of a
// method reached through the class of.
type laterActuals struct {
	args []ast.Expr
	in   *Scope
	of   *Class
}

// laterType is the first argument of a $bits or the like, written in scope in,
// that is worked out only when the call is evaluated (see binder.sizeLater).
type laterType struct {
	exprInfo
	in *Scope
}

// CastKind says what a cast does.
type CastKind uint8

const (
	// CastType converts to a named or built-in type, "T'(x)".
	CastType CastKind = iota
	// CastSize changes the width, "8'(x)".
	CastSize
	// CastSign changes the signedness, "signed'(x)" and "unsigned'(x)".
	CastSign
)

// BCast is a cast. The node's Type is the target.
type BCast struct {
	exprInfo
	Kind CastKind
	X    BoundExpr
	// unsure marks a cast to a type or size that is not known here, so that
	// its value is not either.
	unsure bool
	// over marks a cast to a size past any type of this tool of an operand
	// that is worked out in that many bits.
	over bool
}

// BInside is "X inside {Ranges}"; a range is a BRange. Each member has the type
// it is compared with X in, but X has its own, as that of one comparison need
// not be that of another (LRM 11.4.13).
type BInside struct {
	exprInfo
	X      BoundExpr
	Ranges []BoundExpr
	// types are those of each member's comparisons, and left and several what
	// leftIn gives for them.
	types   []memberTypes
	left    BoundExpr
	several bool
}

// BRange is "[Lo:Hi]" in an inside set.
type BRange struct {
	exprInfo
	Lo, Hi BoundExpr
}

// BAssign is an assignment used as an expression, "(a = b)" or "(a += b)".
type BAssign struct {
	exprInfo
	Op       string
	LHS, RHS BoundExpr
}

// BIncDec is "++x", "x--" and the like.
type BIncDec struct {
	exprInfo
	Op     string
	Prefix bool
	X      BoundExpr
}

// BAssignPattern is an assignment pattern "'{...}" used where the type of the
// target is known (LRM 10.9): Items has the bound values of the elements of
// an array or the members of a struct, in order, after the pattern's
// positional, replicated, keyed and default entries are matched up with them.
// Without Runs, each item is one element or member. A value given to many
// elements ("default:", a replication) is held once, with a run saying how
// many it is given to, so a pattern costs what is written in it, not what its
// target holds (an array may have 2^24 elements, LRM 7.4.2). Len and Elements
// give the elements one by one.
type BAssignPattern struct {
	exprInfo
	Items []BoundExpr
	// ElemTypes is the type each item is converted to, as an assignment to the
	// element or member does.
	ElemTypes []Type
	// Keys are the keys of an associative array pattern, one per item
	// (LRM 10.9.2); nil for any other pattern.
	Keys []BoundExpr
	// Runs, unless nil, say how Items repeat: each run takes the next Len
	// items, in order, and gives them Times over. Nil if every item is given
	// once, and always for a struct, whose Items[i] is member i.
	Runs []PatternRun
}

// PatternRun is a stretch of an assignment pattern's elements: the next Len
// of its Items given Times over (see BAssignPattern.Runs). "'{3{a, b}}" is
// one run of two items three times, and "'{default: 0}" one run of a single
// item as many times as there are elements.
type PatternRun struct {
	Len, Times int
}

// Len is the number of elements, or members, the pattern gives values to; for
// an associative array pattern, the number of its keys.
func (n *BAssignPattern) Len() int {
	if n.Runs == nil {
		return len(n.Items)
	}
	total := 0
	for _, r := range n.Runs {
		total += r.Len * r.Times
	}
	return total
}

// Elements yields the value of each element, or member, in order, with the
// type it is converted to. It yields Len values, so a pattern over a large
// array is better read by its Runs.
func (n *BAssignPattern) Elements() iter.Seq2[BoundExpr, Type] {
	return func(yield func(BoundExpr, Type) bool) {
		if n.Runs == nil {
			for i, it := range n.Items {
				if !yield(it, n.ElemTypes[i]) {
					return
				}
			}
			return
		}
		start := 0
		for _, r := range n.Runs {
			for range r.Times {
				for i := start; i < start+r.Len; i++ {
					if !yield(n.Items[i], n.ElemTypes[i]) {
						return
					}
				}
			}
			start += r.Len
		}
	}
}

// repeat records that the last k items added to the pattern are given times
// over (see Runs). Runs are made only once an item repeats; items each given
// once before then are one run of their own.
func (n *BAssignPattern) repeat(k, times int) {
	if times == 1 && n.Runs == nil {
		return
	}
	if n.Runs == nil {
		if before := len(n.Items) - k; before > 0 {
			n.Runs = append(n.Runs, PatternRun{before, 1})
		}
	}
	if last := len(n.Runs) - 1; times == 1 && last >= 0 && n.Runs[last].Times == 1 {
		n.Runs[last].Len += k
		return
	}
	n.Runs = append(n.Runs, PatternRun{k, times})
}

// BTagged is a tagged union expression, "tagged Member [X]" (LRM 7.3.2),
// bound against the union it is assigned to. Member is the member's index; X
// is nil for a void member.
type BTagged struct {
	exprInfo
	Member int
	X      BoundExpr
}

// BThis is "this", or "super" when Super is set (LRM 8.11, 8.15): the object
// a method runs on, typed as its class or the base class.
type BThis struct {
	exprInfo
	Super bool
}

// BNew is "new(args)" making an object of class Class, with Ctor its
// constructor (nil if it has none), or "new h", a shallow copy of the object
// Copy (LRM 8.7, 8.12).
type BNew struct {
	exprInfo
	Class   *Class
	Ctor    *Symbol
	Args    []BoundExpr
	Formals []int
	Copy    BoundExpr
}

// BBad stands for an expression that could not be bound, or whose form the
// binder gives no type: an assignment pattern, "new" or tagged expression with
// no target type to give it one, a streaming concatenation, a dynamic array's
// "new[]", a "dist" and a value range. Its type is Invalid, so nothing that uses it reports a further error.
type BBad struct {
	exprInfo
}

// WalkBound calls f for e and every node below it in source order, stopping
// the descent below a node when f returns false.
func WalkBound(e BoundExpr, f func(BoundExpr) bool) {
	if e == nil || !f(e) {
		return
	}
	each := func(list []BoundExpr) {
		for _, c := range list {
			WalkBound(c, f)
		}
	}
	switch n := e.(type) {
	case *BUnary:
		WalkBound(n.X, f)
	case *BBinary:
		WalkBound(n.X, f)
		WalkBound(n.Y, f)
	case *BCond:
		WalkBound(n.Cond, f)
		WalkBound(n.Then, f)
		WalkBound(n.Else, f)
	case *BConcat:
		each(n.Elems)
	case *BStream:
		each(n.Elems)
	case *BArrayConcat:
		each(n.Elems)
	case *BReplicate:
		WalkBound(n.Count, f)
		each(n.Elems)
	case *BIndex:
		WalkBound(n.X, f)
		WalkBound(n.Index, f)
	case *BPartSelect:
		WalkBound(n.X, f)
		WalkBound(n.Left, f)
		WalkBound(n.Right, f)
	case *BMember:
		WalkBound(n.X, f)
	case *BCall:
		WalkBound(n.Recv, f)
		each(n.Args)
	case *BCast:
		WalkBound(n.X, f)
	case *BInside:
		WalkBound(n.X, f)
		each(n.Ranges)
	case *BRange:
		WalkBound(n.Lo, f)
		WalkBound(n.Hi, f)
	case *BAssign:
		WalkBound(n.LHS, f)
		WalkBound(n.RHS, f)
	case *BIncDec:
		WalkBound(n.X, f)
	case *BAssignPattern:
		each(n.Items)
	}
}
