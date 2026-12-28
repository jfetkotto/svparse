package parser

import (
	"reflect"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// ownTypes gives every Type in f its own copies of the parts that
// declarators of one statement share, so the tree stays a tree.
//
// "struct {int x;} a, b;" and "cls #(8) c, d;" produce a Variable per name,
// each holding a copy of the same Type value: a copy shares its slices and its
// Inline pointer with the others. Left alone, Walk would visit the shared
// aggregate or override once per declarator, and a fill that writes into it
// would hang one set of expression nodes under every owner.
//
// The first Type to claim an Inline aggregate keeps it; each later one gets a
// deep copy, which keeps the original's Position. Two declarators therefore
// have equal-looking but distinct aggregates, and "same Position" is how to
// tell they were written as one type.
func ownTypes(root ast.Node) {
	claimed := make(map[ast.Decl]bool)
	claimedRefs := make(map[*ast.TypeRef]bool)
	ast.Inspect(root, func(n ast.Node) bool {
		t, ok := n.(*ast.Type)
		if !ok {
			return true
		}
		if len(t.ParamOverrides) > 0 {
			t.ParamOverrides = slices.Clone(t.ParamOverrides)
		}
		if len(t.QualifierOverrides) > 0 {
			t.QualifierOverrides = slices.Clone(t.QualifierOverrides)
		}
		t.ScopeOverrides = cloneScopeOverrides(t.ScopeOverrides)
		if t.Inline != nil {
			if claimed[t.Inline] {
				t.Inline = cloneAggregate(t.Inline)
			}
			claimed[t.Inline] = true
		}
		if t.TypeRef != nil {
			if claimedRefs[t.TypeRef] {
				t.TypeRef, _ = cloneExpr(t.TypeRef).(*ast.TypeRef)
			}
			claimedRefs[t.TypeRef] = true
		}
		return true
	})
}

// cloneAggregate deep-copies an anonymous struct, union, or enum, including
// aggregates nested in its members. It runs before fillExprs, so the
// placeholders it shares (never mutated) need no copying.
func cloneAggregate(d ast.Decl) ast.Decl {
	switch d := d.(type) {
	case *ast.Struct:
		c := *d
		if c.Origin == nil {
			c.Origin = &d.Position
		}
		c.Members = cloneMembers(d.Members)
		return &c
	case *ast.Union:
		c := *d
		if c.Origin == nil {
			c.Origin = &d.Position
		}
		c.Members = cloneMembers(d.Members)
		return &c
	case *ast.Enum:
		c := *d
		if c.Origin == nil {
			c.Origin = &d.Position
		}
		c.BaseType = cloneType(d.BaseType)
		c.Members = slices.Clone(d.Members)
		return &c
	}
	return d
}

func cloneMembers(ms []ast.Variable) []ast.Variable {
	out := slices.Clone(ms)
	for i := range out {
		out[i].Type = cloneType(out[i].Type)
	}
	return out
}

func cloneScopeOverrides(so [][]ast.ParamOverride) [][]ast.ParamOverride {
	if so == nil {
		return nil
	}
	out := make([][]ast.ParamOverride, len(so))
	for i := range so {
		out[i] = slices.Clone(so[i])
	}
	return out
}

func cloneType(t ast.Type) ast.Type {
	t.ParamOverrides = slices.Clone(t.ParamOverrides)
	t.QualifierOverrides = slices.Clone(t.QualifierOverrides)
	t.ScopeOverrides = cloneScopeOverrides(t.ScopeOverrides)
	if t.TypeRef != nil {
		t.TypeRef, _ = cloneExpr(t.TypeRef).(*ast.TypeRef)
	}
	if t.Inline != nil {
		t.Inline = cloneAggregate(t.Inline)
	}
	return t
}

// pendingSpan stands in an expression field for a span the declaration parser
// captured and fillExprs has yet to parse. It embeds BadExpr to be an
// ast.Expr that Walk treats as a leaf. None is left in a finished tree.
type pendingSpan struct{ ast.BadExpr }

// deferSpan is a placeholder for toks, or nil for an empty span.
func deferSpan(toks []preprocessor.Token) ast.Expr {
	if len(toks) == 0 {
		return nil
	}
	return &pendingSpan{ast.BadExpr{Tokens: toks}}
}

// spanOf returns the tokens of a span still to be parsed, nil for any other
// expression.
func spanOf(e ast.Expr) []preprocessor.Token {
	if s, ok := e.(*pendingSpan); ok {
		return s.Tokens
	}
	return nil
}

// resolve parses e with parse if it is a placeholder, and otherwise returns
// it: expression-position parsing sets some of these fields directly.
func resolve(e ast.Expr, parse func([]preprocessor.Token) ast.Expr) ast.Expr {
	if s, ok := e.(*pendingSpan); ok {
		return parse(s.Tokens)
	}
	return e
}

// fillExprs parses every expression span the declaration parser captured.
//
// It is a pass over the finished declaration tree rather than a change to each
// place a span is captured. The declaration parser finds the span boundaries,
// so recovery does not depend on the expression grammar; this pass only
// interprets what was captured.
//
// A span that does not parse completely and cleanly becomes a *ast.BadExpr
// over the whole span, so a consumer can still tell it was there, and its
// first error is returned. Parse reports that error after the declaration
// errors.
func fillExprs(root ast.Node) (errs []Error) {
	// span parses a plain expression, typed one that may also be a data type.
	span := func(t []preprocessor.Token) ast.Expr { return parseSpan(t, false, &errs) }
	typed := func(t []preprocessor.Token) ast.Expr { return parseSpan(t, true, &errs) }
	param := func(t []preprocessor.Token) ast.Expr { return parseParamSpan(t, &errs) }
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Variable:
			n.InitialExpr = resolve(n.InitialExpr, span)
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.Typedef:
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.Parameter:
			// A "parameter type T = ..." default is a data type, so a bare
			// name there is a type-or-expression to be resolved later.
			if n.Type.Name == "type" {
				n.DefaultExpr = resolve(n.DefaultExpr, typed)
			} else if lim, ok := pulseLimits(n.IsSpecparam, spanOf(n.DefaultExpr)); ok {
				n.DefaultExpr = param(lim[0])
				if len(lim) > 1 {
					n.ErrorLimit = param(lim[1])
				}
			} else {
				n.DefaultExpr = resolve(n.DefaultExpr, param)
			}
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.EnumMember:
			if n.Range != nil {
				count := spanOf(n.Range.LeftExpr)
				r := filledDims([]ast.Dim{*n.Range}, &errs)[0]
				n.Range = &r
				if names := n.Names(); len(names) == 1 && names[0] == n.Name && len(count) > 0 {
					t := count[0]
					errs = append(errs, Error{Clause: "6.19.2", File: t.File, Line: t.Line, Character: t.Character, Message: "an enum member range takes positive numbers"})
				}
			}
			n.ValueExpr = resolve(n.ValueExpr, span)
		case *ast.Port:
			n.DefaultExpr = resolve(n.DefaultExpr, span)
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.PortDecl:
			n.DefaultExpr = resolve(n.DefaultExpr, span)
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.Arg:
			n.DefaultExpr = resolve(n.DefaultExpr, span)
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.Instance:
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.GateInstance:
			n.UnpackedDims = filledDims(n.UnpackedDims, &errs)
		case *ast.Type:
			n.PackedDims = filledDims(n.PackedDims, &errs)
			n.InterfaceSelect = filledDims(n.InterfaceSelect, &errs)
		case *ast.ParamOverride:
			// An override value may be a type.
			n.ValueExpr = resolve(n.ValueExpr, typed)
		case *ast.PortConnection:
			toks := spanOf(n.ConnExpr)
			if len(toks) > 1 && toks[0].Kind == token.KindKeyword {
				if t := toks[0].Text; t == "posedge" || t == "negedge" || t == "edge" {
					n.Edge, toks = t, toks[1:]
				}
			}
			if toks != nil {
				n.ConnExpr = parseConnSpan(toks, &errs)
			}
		case *ast.Class:
			if len(n.ExtendsArgExprs) == 1 {
				if toks := spanOf(n.ExtendsArgExprs[0]); toks != nil {
					n.ExtendsArgExprs = parseArgSpan(toks, &errs)
				}
			}
		}
		return true
	})
	return errs
}

// filledDims returns a copy of ds with each dimension's bounds parsed. It
// copies because dimension arrays are shared: "logic [7:0] a, b, c;" yields
// three Variables whose Types hold the same slice, and parsing in place would
// hang one set of expression nodes under all three, turning the tree into a
// graph.
func filledDims(ds []ast.Dim, errs *[]Error) []ast.Dim {
	if len(ds) == 0 {
		return ds
	}
	out := slices.Clone(ds)
	for i := range out {
		d := &out[i]
		left, right := spanOf(d.LeftExpr), spanOf(d.RightExpr)
		if left == nil && right == nil {
			continue // "[]", or already parsed (an expression-position type's are)
		}
		if len(left) == 1 && left[0].Kind == token.KindMul && right == nil {
			d.Wildcard, d.LeftExpr = true, nil // "[*]", a wildcard associative array index (LRM 7.8.1)
			continue
		}
		// A lone name, "[N]", is a size or an associative array's index type.
		d.LeftExpr = parseSpan(left, right == nil, errs)
		d.RightExpr = parseSpan(right, false, errs)
	}
	return out
}

// parseSpan parses a captured span as one expression: nil for an empty span, the
// tree if the whole span parsed without error, otherwise a BadExpr over all of
// it, with its first error added to errs. If wrap, a name-shaped result is
// marked as type-or-expression.
func parseSpan(toks []preprocessor.Token, wrap bool, errs *[]Error) ast.Expr {
	if len(toks) == 0 {
		return nil
	}
	p := &parser{toks: toks}
	e := p.parseExpr()
	if p.spanFailed(errs) {
		return p.badSpan(toks)
	}
	if wrap {
		e = markTypeOrExpr(e)
	}
	return e
}

// parseConnSpan parses a port connection. As an actual argument of a checker
// instance it may also be a sequence or property expression, with or without
// a clocking event (LRM 17.3), which parseArg reads.
func parseConnSpan(toks []preprocessor.Token, errs *[]Error) ast.Expr {
	if len(toks) == 0 {
		return nil
	}
	p := &parser{toks: toks}
	e := p.parseArg(false)
	if p.spanFailed(errs) {
		return p.badSpan(toks)
	}
	return e
}

// parseParamSpan parses a parameter's value, which may be "min:typ:max" (LRM
// A.2.4).
func parseParamSpan(toks []preprocessor.Token, errs *[]Error) ast.Expr {
	if len(toks) == 0 {
		return nil
	}
	p := &parser{toks: toks}
	e := p.parseMinTypMax()
	if p.spanFailed(errs) {
		return p.badSpan(toks)
	}
	return e
}

// parseArgSpan parses a raw call-argument list (without its parentheses), as
// a Call's Args are parsed.
func parseArgSpan(toks []preprocessor.Token, errs *[]Error) []ast.Expr {
	if len(toks) == 0 {
		return nil
	}
	p := &parser{toks: toks}
	var args []ast.Expr
	for {
		args = append(args, p.parseArg(false))
		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance()
	}
	if p.spanFailed(errs) {
		return []ast.Expr{p.badSpan(toks)}
	}
	return args
}

// spanFailed reports whether p, having parsed a captured span, failed to read
// all of it cleanly, and adds the reason to errs.
func (p *parser) spanFailed(errs *[]Error) bool {
	if p.soft > 0 && p.soft == len(p.errs) && len(p.suppressed) == 0 && p.peek().Kind == token.KindEOF {
		// Read whole: keep the tree, and report every error.
		*errs = append(*errs, p.errs...)
		return false
	}
	if len(p.errs) == 0 && len(p.suppressed) == 0 {
		t := p.peek()
		if t.Kind == token.KindEOF {
			return false
		}
		p.errorf(t, "11.2", "unexpected %q in expression", t.Text)
	}
	*errs = append(*errs, append(p.errs, p.suppressed...)[0])
	return true
}

// badSpan is a BadExpr covering every token of toks.
func (p *parser) badSpan(toks []preprocessor.Token) ast.Expr {
	b := &ast.BadExpr{Tokens: toks}
	b.SetPos(p.tokensSpan(toks))
	return b
}

var tokenSliceType = reflect.TypeOf([]preprocessor.Token(nil))

// cloneExpr deep-copies an expression tree. It is reflection-based because it
// serves the few places where one parsed expression has to be given to several
// owners ("wire #5 a, b;", "var type(x) a, b;") and nothing else is worth a
// hand-written copy of all forty node types. Raw token spans are shared: they
// are never mutated.
func cloneExpr(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	return deepCopy(reflect.ValueOf(e)).Interface().(ast.Expr)
}

func cloneExprs(es []ast.Expr) []ast.Expr {
	if es == nil {
		return nil
	}
	out := make([]ast.Expr, len(es))
	for i, e := range es {
		out[i] = cloneExpr(e)
	}
	return out
}

func deepCopy(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type().Elem())
		c.Elem().Set(deepCopy(v.Elem()))
		return c
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type()).Elem()
		c.Set(deepCopy(v.Elem()))
		return c
	case reflect.Struct:
		c := reflect.New(v.Type()).Elem()
		c.Set(v) // a shallow copy first, which also carries the unexported position
		for i := 0; i < v.NumField(); i++ {
			if c.Field(i).CanSet() {
				c.Field(i).Set(deepCopy(v.Field(i)))
			}
		}
		return c
	case reflect.Slice:
		if v.IsNil() || v.Type() == tokenSliceType {
			return v
		}
		c := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			c.Index(i).Set(deepCopy(v.Index(i)))
		}
		return c
	}
	return v
}

// pulseLimits splits the value of a pulse control specparam,
// "( reject_limit [, error_limit] )" (LRM 30.9, A.2.4), into its limits. A
// specparam whose value is any other expression reports false and is parsed
// as one expression.
func pulseLimits(isSpecparam bool, t []preprocessor.Token) ([][]preprocessor.Token, bool) {
	if !isSpecparam || len(t) < 3 || t[0].Kind != token.KindLParen || t[len(t)-1].Kind != token.KindRParen ||
		t[len(t)-2].Kind == token.KindComma {
		return nil, false
	}
	groups, end, closed := preprocessor.SplitBalancedArgs(t, 1)
	if !closed || end != len(t) || len(groups) != 2 {
		return nil, false
	}
	return groups, true
}
