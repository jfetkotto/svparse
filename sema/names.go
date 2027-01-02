package sema

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// CheckNames binds every expression of the design elements (modules,
// interfaces, programs, packages) and returns the names that do not resolve
// (LRM 23.9, 26): an identifier used in an expression, statement, port
// connection, range or initialiser that no enclosing scope, import or package
// declares, and calls of functions that are not declared. The result is sorted
// by position.
//
// It reports undeclared names, plus constant-dimension, argument-count, class
// member and duplicate-name errors found while binding (see diag.CodeInvalidExpression,
// CodeClassRule and CodeNotConstant). Other type and width problems are for
// the callers that need them (Bind returns them). Class bodies, constraints,
// randsequences, covergroups, clocking blocks and the bodies of properties and
// sequences are looked into; a class whose base cannot be found is skipped,
// since it inherits members that cannot be seen. Primitives (UDPs) and checkers
// are not looked into.
//
// A bare identifier is not reported where the language declares it implicitly
// (LRM 6.10): the target of a continuous assignment and a signal wired to an
// instance or gate terminal become one-bit nets (see the elaborator's
// ImplicitNets for those).
func (m *Model) CheckNames() []diag.Diagnostic { return m.CheckNamesIn(nil) }

// CheckNamesIn is CheckNames for the files whose path is in files (nil means
// all of them): an editor that has changed one file of a large design needs
// the answer for that file only. A name is still resolved against the whole
// compilation; what is skipped is binding the expressions of the other files.
func (m *Model) CheckNamesIn(files map[string]bool) []diag.Diagnostic {
	c := &nameChecker{m: m, implicit: map[*Scope]map[string]bool{}, declared: map[ast.Node]bool{},
		fileOrder: make(map[string]int, len(m.comp.files))}
	for i, f := range m.comp.files {
		c.fileOrder[f.Path] = i
	}
	for _, f := range m.comp.files {
		if files != nil && !files[f.Path] {
			continue
		}
		us, _ := m.UnitScope(f.Path)
		ast.Walk(&nameWalker{c: c, scope: us}, f)
		ast.Walk(&overrideWalker{c: c, scope: us}, f)
		if c.hasClocking() {
			ast.Walk(&clockvarWalker{c: c, s: us}, f)
		}
	}
	return c.set.Sorted()
}

type nameChecker struct {
	// up collects the upward calls of one bind (see binder.upCalls), kept
	// to be reused rather than made again for every expression.
	up        []pendingUpward
	gateNames map[*Scope]map[string]bool
	imports   map[*Scope]map[string]string // explicit imports seen, name to package
	exported  map[*Scope]map[string]bool   // DPI exports seen
	aggMember map[*ast.Variable]bool       // members of a struct or union, which may be rand
	open      map[*ast.Type]bool           // argument types of a DPI import with an unsized packed dimension
	// typedefs and wildcardList index the items of a scope, made when first
	// needed (see typedefsNamed and wildcardImports).
	typedefs     map[*Scope]map[string][]*ast.Typedef
	wildcardList map[*Scope][]*ast.Import
	m            *Model
	in           *Instance // whose values to judge with, nil for those of the declarations
	quiet        bool      // see asker
	set          diag.Set
	// implicit holds, per design element or generate block, the names its
	// connections and continuous assignments have declared implicitly so far
	// (LRM 6.10): expressions after them in that scope, and in the blocks
	// within it, may use them.
	implicit map[*Scope]map[string]bool
	// declared holds the variable, net, parameter and enum member
	// declarations walked so far.
	declared map[ast.Node]bool
	// fileOrder is each file's place in the compilation, which orders the
	// declarations of one compilation unit spread over several files.
	fileOrder map[string]int
	// loops holds what mayLoop found.
	loops map[*Symbol]bool
	// ignore holds names that are in scope without a declaration the scope
	// tables know: inside a randsequence, the productions, their arguments and
	// the variables of its code blocks (LRM 18.17).
	ignore map[string]bool
	// elsewhere is that of the overrideWalker at work.
	elsewhere func(name string) bool
	// assertionNames holds, inside the body of a sequence or property, its
	// formal arguments and local variables, true for one that is a value (a
	// local variable or local variable formal argument, LRM 16.8.2, 16.10).
	// The body is bound in the enclosing scope, where the name may be
	// something else.
	assertionNames map[string]bool
	// suppress is positive while walking a class whose base is unknown.
	suppress int
	// objectConstraints is positive while walking the inline constraints of
	// a class's randomize() with no identifier list, where a call is not
	// reported as one of a value (see ObjectInlineConstraints).
	objectConstraints int
	// arrayConcat holds the concatenations assigned to an unpacked array, a
	// dynamic array or a queue: unpacked array concatenations (LRM 10.10),
	// whose operands are elements, not bits.
	arrayConcat map[*ast.Concat]bool
	// b binds each expression, reset for each: one binder for the whole
	// check, not one per expression (Model.Bind).
	b binder
	// coverage is positive inside a covergroup, where braces hold value range
	// lists (bins, "intersect {1}"), not concatenations (LRM 19.5, 19.6).
	coverage int
	// clockingSeen is 2 if the design declares a clocking block, 1 if it does
	// not and 0 until hasClocking has looked.
	clockingSeen int8
	// clockingNames are the canonical names of the design's clocking blocks,
	// set by hasClocking: a name spelled otherwise cannot name one, and is
	// not looked up by the clockvar walk.
	clockingNames map[string]bool
	// clockvarSeen, when set (by a test), is told of every member select the
	// clockvar walk reaches or deliberately passes over.
	clockvarSeen func(*ast.MemberSelect)
	// cyclic is what reachesCycle has worked out for each typedef.
	cyclic map[*Symbol]bool
}

func (c *nameChecker) warnf(clause string, at ast.Position, format string, args ...any) {
	if c.suppress == 0 {
		c.set.Add(diag.Diagnostic{Code: diag.CodeNonStandard, Clause: clause, Severity: diag.Warning, Range: at, Message: fmt.Sprintf(format, args...)})
	}
}

// unsizedConcats warns of an unsized constant operand of a concatenation or
// of the elements a replication repeats: LRM 11.4.12 forbids it, but tools
// accept it with a width of 32 bits ('0 and '1: one bit), so "{'0, x}" meant
// as a zero-filled vector is one bit wider than x, whatever it is assigned to.
// A replication's count is a constant of its own and is not an operand. One
// warning per concatenation, at the first such operand, as slang reports it.
func (c *nameChecker) unsizedConcats(e ast.Expr) {
	if c.suppress > 0 || c.coverage > 0 {
		return
	}
	ast.Inspect(e, func(n ast.Node) bool {
		var elems []ast.Expr
		switch n := n.(type) {
		case *ast.Concat:
			if !c.arrayConcat[n] {
				elems = n.Elems
			}
		case *ast.Replicate:
			if !n.Pattern {
				elems = n.Elems
			}
		}
		for _, el := range elems {
			if lit, ok := el.(*ast.Literal); ok && unsizedLiteral(lit) {
				// '0 and '1 are used so widely, and fill to one bit here, that they
				// stay a warning; an unsized number is plainly illegal.
				width, sev := 32, diag.Error
				if lit.Kind == ast.LitUnbasedUnsized {
					width, sev = 1, diag.Warning
				}
				c.set.Add(diag.Diagnostic{Code: diag.CodeUnsizedConcat, Clause: "11.4.12", Severity: sev, Range: lit.Pos(),
					Message: fmt.Sprintf("unsized constant %s in a concatenation is taken as %d bit(s) wide", lit.Text, width)})
				break
			}
		}
		return true
	})
}

// noteDeclConcat notes a declaration's initial value as an unpacked array
// concatenation when the declared type is an unpacked array: "int p[2] = {0,
// 0}".
func (c *nameChecker) noteDeclConcat(s *Scope, name string, init ast.Expr) {
	if _, ok := unparen(init).(*ast.Concat); !ok || s == nil {
		return
	}
	if sym := s.Lookup(name).Symbol; sym != nil {
		t, _ := c.m.TypeOf(sym)
		if IsInvalid(t) {
			t, _ = c.m.undecided().TypeOf(sym) // "int e[N]" with a genvar N
		}
		c.noteArrayConcat(t, init)
	}
}

// noteAssignConcat is noteDeclConcat for an assignment.
func (c *nameChecker) noteAssignConcat(s *Scope, lhs, rhs ast.Expr) {
	if _, ok := unparen(rhs).(*ast.Concat); !ok || s == nil || lhs == nil {
		return
	}
	be, _ := c.m.Query(s, lhs)
	if IsInvalid(be.Type()) {
		be, _ = c.m.undecided().Query(s, lhs)
	}
	c.noteArrayConcat(be.Type(), rhs)
}

func (c *nameChecker) noteArrayConcat(t Type, rhs ast.Expr) {
	cat, ok := unparen(rhs).(*ast.Concat)
	if !ok {
		return
	}
	switch Resolve(t).(type) {
	case *UnpackedArray, *DynamicArray, *Queue:
		if c.arrayConcat == nil {
			c.arrayConcat = map[*ast.Concat]bool{}
		}
		c.arrayConcat[cat] = true
	}
}

// unsizedLiteral reports whether an integer literal has no size: "'0", "42" or
// "'hF", as against "8'hF" (LRM 5.7.1).
func unsizedLiteral(lit *ast.Literal) bool {
	switch lit.Kind {
	case ast.LitUnbasedUnsized:
		return true
	case ast.LitInt:
		i := strings.IndexByte(lit.Text, '\'')
		return i < 0 || strings.TrimSpace(lit.Text[:i]) == ""
	}
	return false
}

// noHierarchy warns of a name through an interface instance in a parameter's
// value, where hierarchical names are not allowed (LRM 6.20.2) though
// simulators take these. A module instance's is an error, from evaluation.
func (c *nameChecker) noHierarchy(s *Scope, e ast.Expr) {
	if s == nil || e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		m, ok := x.(*ast.MemberSelect)
		if !ok {
			return true
		}
		base := m.X
		for ix, ok := base.(*ast.Index); ok; ix, ok = base.(*ast.Index) {
			base = ix.X
		}
		id, ok := base.(*ast.Ident)
		if !ok {
			return true
		}
		inst := s.Lookup(id.Name).Symbol
		if inst == nil || inst.Kind != SymInstance {
			return true
		}
		if def, ok := c.m.comp.Lookup(inst.Target); ok && def.Kind == DefInterface {
			c.warnf("6.20.2", m.Pos(), "%q is read through the hierarchy in a parameter value", id.Name+"."+m.Member)
		}
		return true
	})
}

// netScope is the scope an implicit net referred to in s belongs to: the
// generate block, or else the design element (LRM 6.10).
func netScope(s *Scope) *Scope {
	for ; s != nil; s = s.Parent {
		switch s.Kind {
		case ScopeGenerate, ScopeModule, ScopeInterface, ScopeProgram:
			return s
		}
	}
	return nil
}

// isImplicit reports whether name is an implicit net visible in s.
func (c *nameChecker) isImplicit(s *Scope, name string) bool {
	for ; s != nil; s = s.Parent {
		if c.implicit[s][canonName(name)] {
			return true
		}
	}
	return false
}

// note records the use of a name that declares an implicit net if nothing has
// declared it before (LRM 6.10).
func (c *nameChecker) note(s *Scope, e ast.Expr) {
	switch e := e.(type) {
	case *ast.Ident:
		ns := netScope(s)
		if ns == nil || c.isImplicit(s, e.Name) {
			return
		}
		if sym := s.Lookup(e.Name).Symbol; sym != nil {
			c.checkOrder(s, e, sym)
			return
		}
		if c.implicit[ns] == nil {
			c.implicit[ns] = map[string]bool{}
		}
		c.implicit[ns][canonName(e.Name)] = true
	case *ast.Paren:
		c.note(s, e.X)
	case *ast.Concat:
		for _, el := range e.Elems {
			c.note(s, el)
		}
	}
}

// checkOrder reports a connection, terminal or assignment target that names a
// net or variable declared only after it. In the same scope that is an error:
// the use has already declared an implicit net of the name. Declared later in a
// scope around a generate block, it is a different net from the block's.
func (c *nameChecker) checkOrder(s *Scope, id *ast.Ident, sym *Symbol) {
	if _, ok := sym.Decl.(*ast.Variable); !ok || sym.Kind != SymVariable && sym.Kind != SymNet || c.declared[sym.Decl] || c.suppress > 0 {
		return
	}
	d := usedBefore(id)
	ns, around := netScope(s), false
	for sc := s; sc != nil; sc = sc.Parent {
		if sc == sym.Scope {
			if around {
				d.Severity = diag.Warning
				d.Message = fmt.Sprintf("%q is declared later, outside this generate block: here it is a different, implicit net", id.Name)
				d.Clause = "6.10"
			}
			c.set.Add(d)
			return
		}
		around = around || sc == ns
	}
}

// usedBefore is the error for a name used above its declaration. Data is
// declared before it is used, apart from implicit nets (LRM 6.5); only task
// and function names may refer forward (LRM 3.12.1, 13.7).
func usedBefore(id *ast.Ident) diag.Diagnostic {
	return diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "6.5", Severity: diag.Error, Range: id.Pos(),
		Message: fmt.Sprintf("%q is used before its declaration", id.Name)}
}

// usedAbove reports whether id, written in scope s, can only mean sym, which is
// declared below it. A value of the name declared before id in a scope further
// out is what it means otherwise (LRM 26.3). One that a wildcard import
// supplies makes a later declaration in the scope of the import illegal, which
// is reported here.
func (c *nameChecker) usedAbove(s *Scope, id *ast.Ident, sym *Symbol) bool {
	if !c.declaredLater(s, id, sym) || c.declaredAfterImportUse(id.Name, id.Pos(), sym) {
		return false
	}
	means, below := s.valueOver(id.Name, id.Pos(), id)
	if below != nil {
		c.declaredAfterImportUse(id.Name, id.Pos(), below)
	}
	return means == sym
}

// declaredLater reports whether sym, which id in scope s resolves to, is a
// variable, net, parameter or enum member of a scope around s that the walk has not reached
// and that is declared below id, in the same file or in a later file of the
// compilation unit. Both must hold, so that a declaration in a construct the
// walk skips, in a file it skips, or written by a macro, is never taken for a
// later one. A member of an enum is declared after its own value (see
// beforeMember).
func (c *nameChecker) declaredLater(s *Scope, id *ast.Ident, sym *Symbol) bool {
	if c.suppress == 0 && beforeMember(sym, id) {
		return true
	}
	if c.suppress > 0 || c.declared[sym.Decl] || id.Pos().Expansion != nil {
		return false
	}
	var at ast.Position
	switch d := sym.Decl.(type) {
	case *ast.Variable:
		if sym.Kind != SymVariable && sym.Kind != SymNet {
			return false
		}
		at = d.Pos()
	case *ast.EnumMember:
		at = d.Pos()
	case *ast.Parameter:
		if sym.Kind != SymParameter {
			return false
		}
		at = d.Pos()
	default:
		return false
	}
	use := id.Pos()
	if at.Expansion != nil {
		return false
	}
	if at.File == use.File {
		if at.Line < use.Line || at.Line == use.Line && at.Character <= use.Character {
			return false
		}
	} else if a, ok := c.fileOrder[at.File]; !ok || a <= c.fileOrder[use.File] {
		// An included file is not ordered, nor is a file before this one.
		return false
	} else if _, ok := c.fileOrder[use.File]; !ok {
		return false
	}
	for sc := s; sc != nil; sc = sc.Parent {
		if sc == sym.Scope {
			return true
		}
	}
	return false
}

// selectIndexes looks at the names in the indexes of a member access chain:
// "i" and "j" of "a[i].b[j].c".
func (c *nameChecker) selectIndexes(s *Scope, e ast.Expr, hier bool) {
	for {
		switch x := e.(type) {
		case *ast.MemberSelect:
			e = x.X
		case *ast.Index:
			c.valueNames(s, x.Index, hier)
			e = x.X
		case *ast.RangeSelect:
			c.valueNames(s, x.Left, hier)
			c.valueNames(s, x.Right, hier)
			e = x.X
		case *ast.Paren:
			e = x.X
		default:
			return
		}
	}
}

// rootIdent is the name a select or member access starts from: "s" of
// "s.f[0].g".
func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.MemberSelect:
			e = x.X
		case *ast.Index:
			e = x.X
		case *ast.RangeSelect:
			e = x.X
		case *ast.Paren:
			e = x.X
		default:
			return nil
		}
	}
}

// noteOperands is note for an instance's port connection: see NetOperands.
func (c *nameChecker) noteOperands(s *Scope, e ast.Expr) {
	for _, id := range NetOperands(e) {
		c.note(s, id)
	}
}

// NetOperands returns the identifiers that an instance's port connection uses
// as operands. LRM 6.10 declares any of them that is declared nowhere as an
// implicit net, not only a bare name: "sub u(.i(a | k))" declares k. A name
// that is selected from, called or looked into is not a net by use ("m[0]"
// needs m declared).
func NetOperands(e ast.Expr) []*ast.Ident {
	var out []*ast.Ident
	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		switch e := e.(type) {
		case *ast.Ident:
			out = append(out, e)
		case *ast.Paren:
			walk(e.X)
		case *ast.Unary:
			walk(e.X)
		case *ast.Binary:
			walk(e.X)
			walk(e.Y)
		case *ast.Conditional:
			walk(e.Cond)
			walk(e.Then)
			walk(e.Else)
		case *ast.Concat:
			for _, el := range e.Elems {
				walk(el)
			}
		case *ast.Replicate:
			for _, el := range e.Elems {
				walk(el)
			}
		}
	}
	walk(e)
	return out
}

// bind resolves every name of e in scope s.
func (c *nameChecker) bind(s *Scope, e ast.Expr) {
	if s == nil || e == nil {
		return
	}
	c.valueNames(s, e, true)
	c.checkNestedTypeOperands(s, e)
	c.inlineConstraints(s, e)
	c.unsizedConcats(e)
	c.partSelectBounds(s, e)
	c.up = c.up[:0]
	c.b = binder{m: c.m, scope: s, upCalls: &c.up}
	c.b.bindSelf(e)
	// A call that no scope around it declares may be found upward (LRM
	// 23.8.1), so it is left for elaboration, where it would have been
	// reported here.
	for _, p := range c.up {
		if c.suppress == 0 && !c.ignore[canonName(p.r.Path[0])] {
			c.m.noteUpwardRef(p.e, p.r)
		}
	}
	ds := c.b.diags()
	for _, d := range ds {
		if d.Code == diag.CodeInvalidExpression {
			// A call of a sequence's formal or local variable was bound to
			// whatever the enclosing scope has of that name (see
			// localVariableCalls).
			if d.Clause == "13.5" && c.objectConstraints > 0 {
				continue
			}
			if d.Clause == "13.5" && c.assertionNames != nil {
				if id := identAt(e, d.Range); id != nil {
					if _, ok := c.assertionNames[canonName(id.Name)]; ok {
						continue
					}
				}
			}
			c.set.Add(d)
			continue
		}
		if c.suppress > 0 {
			continue
		}
		// A hidden local or protected member (LRM 8.18), or a call that does
		// not fit its subroutine (LRM 13.5).
		if d.Code == diag.CodeClassRule || d.Code == diag.CodeArgumentCount {
			c.set.Add(d)
			continue
		}
		if d.Code != diag.CodeUndeclared {
			continue
		}
		if id := identAt(e, d.Range); id != nil && (c.isImplicit(s, id.Name) || c.ignore[canonName(id.Name)]) {
			continue
		}
		c.set.Add(d)
	}
}

// noSpecparams reports a specparam used in the value of a parameter: the two
// live in different worlds (LRM 6.20.5).
func (c *nameChecker) noSpecparams(s *Scope, p *ast.Parameter) {
	if s == nil || p.DefaultExpr == nil {
		return
	}
	ast.Inspect(p.DefaultExpr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if sym := s.Lookup(id.Name).Symbol; sym != nil {
				if sp, ok := sym.Decl.(*ast.Parameter); ok && sp.IsSpecparam {
					c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "6.20.5", Severity: diag.Error, Range: id.Pos(),
						Message: "specparam " + id.Name + " cannot be used in the value of a parameter"})
				}
			}
		}
		return true
	})
}

// typeName reports a type written by name that nothing declares.
func (c *nameChecker) typeName(s *Scope, t *ast.Type) {
	if s == nil || t.Name == "" || t.Inline != nil {
		return
	}
	// A built-in type's keyword names no declaration (see namesUserType).
	if namesUserType(t) {
		// "q::a_t" and "p.a_t" name no local typedef, whatever is declared
		// here under a_t: only a bare name is looked up where it is written.
		var sym *Symbol
		if t.PackageQualifier == "" && t.InterfacePort == "" {
			res := c.typeRef(s, t.Name, t.Position)
			sym = res.Symbol
			c.fromPackage(s, sym, t.Position)
			if c.suppress == 0 {
				c.importedAfterUse(s, t.Name, t.Position, res)
			}
			if sym != nil && c.suppress == 0 && c.typedefLater(s, sym, t) {
				c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "6.18", Severity: diag.Error, Range: t.Position,
					Message: fmt.Sprintf("type %q is used before its declaration", t.Name)})
				return
			}
		} else if t.InterfacePort == "" {
			sym = s.LookupQualifiedAt(append(splitQual(t.PackageQualifier), t.Name), t.Position).Symbol
		}
		// What the name refers to where it is written: with "int a_t;"
		// outside, "a_t x;" above "typedef byte a_t;" names the variable.
		if sym != nil && c.suppress == 0 && notAType(sym, t) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: t.Position,
				Message: fmt.Sprintf("%q is a %s, not a type", t.Name, sym.Kind)})
			return
		}
	}
	// The names in the packed dimensions are bound where the walker meets
	// them, so only the type they apply to is resolved here: working out
	// "[CVA6Cfg.XLEN-1:0]" again for every declaration was a third of the
	// check's time on cva6.
	base := *t
	base.PackedDims = nil
	bt, ds := c.m.ResolveType(s, &base)
	c.packedDimRules(bt, t)
	for _, d := range ds {
		if d.Code == diag.CodeUndeclared || d.Code == diag.CodeClassRule {
			c.set.Add(d)
		}
	}
}

// fromPackage reports sym, which a name inside a package resolved to, if the
// compilation unit declares it: a package shall not refer to the unit's items
// (LRM 26.2, 3.12.1), as it is shared among units that need not have them.
func (c *nameChecker) fromPackage(s *Scope, sym *Symbol, at ast.Position) {
	if c.suppress > 0 || sym == nil || sym.Scope == nil || sym.Scope.Kind != ScopeUnit {
		return
	}
	for k := s; k != nil; k = k.Parent {
		if k.Kind == ScopePackage {
			c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "26.2", Severity: diag.Error, Range: at,
				Message: fmt.Sprintf("package %s refers to %q of the compilation unit", k.Name, sym.Name)})
			return
		}
	}
}

// typedef checks what a typedef names: an alias needs its type to exist, and a
// bare forward declaration ("typedef T;") needs a type T declared in the same
// scope (LRM 6.18).
func (c *nameChecker) typedef(s *Scope, t *ast.Typedef) {
	if s == nil {
		return
	}
	c.forwardKind(s, t)
	switch u := t.Underlying.(type) {
	case *ast.TypeAlias:
		if !dependentAlias(s, &u.Type) {
			c.typeName(s, &u.Type)
		}
	case nil:
		if t.ForwardKind == "" && s.Lookup(t.Name).Symbol == nil {
			c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "6.18", Severity: diag.Error, Range: t.Pos(),
				Message: "forward typedef " + t.Name + " is never defined"})
		}
	}
}

// A typedef may select a type through a type parameter (LRM 8.23).
// Its member can remain unknown until specialization (LRM 8.25).
func dependentAlias(s *Scope, t *ast.Type) bool {
	if s == nil || t.PackageQualifier == "" {
		return false
	}
	sym := s.Lookup(t.PackageQualifier).Symbol
	return sym != nil && sym.Kind == SymTypeParam
}

// edgeTerm binds one entry of an event expression and refuses an edge of a
// real value (LRM 6.12).
func (c *nameChecker) edgeTerm(s *Scope, t *ast.EventTerm) {
	c.bind(s, t.X)
	c.bind(s, t.Iff)
	if t.Edge == "" || t.X == nil || s == nil {
		return
	}
	if be, _ := c.m.Bind(s, t.X); be != nil && IsReal(be.Type()) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "6.12", Severity: diag.Error, Range: t.X.Pos(),
			Message: "a real value has no " + t.Edge + ""})
	}
}

// identAt finds the identifier of e that starts at pos.
func identAt(e ast.Expr, pos ast.Position) *ast.Ident {
	var found *ast.Ident
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if p := id.Pos(); p.Line == pos.Line && p.Character == pos.Character {
				found = id
			}
		}
		return found == nil
	})
	return found
}

// nameWalker walks the design in source order, so that implicit nets exist only
// from where they are declared.
type nameWalker struct {
	c     *nameChecker
	scope *Scope
	// opened is set on the walker openMethod walks a method with, so the
	// method is not checked again.
	opened bool
	// fromBody is set in a port of a non-ANSI header, whose type the body
	// writes: the members of an enum in it are declared there, and not yet
	// where the walk meets them.
	fromBody bool
}

func (w *nameWalker) Visit(n ast.Node) ast.Visitor {
	if shadowedDefinition(w.c.m, n) {
		return nil
	}
	switch n := n.(type) {
	case nil:
		return nil
	case *ast.Function:
		w.c.declaredInClass(w.scope, n.Scope, n.Name, n.Prototype, n.Pos())
		w.c.openArrays(n.DPIImport, n.Args)
		if v := w.openMethod(n, n.Scope); v != nil {
			return v
		}
	case *ast.Task:
		w.c.declaredInClass(w.scope, n.Scope, n.Name, n.Prototype, n.Pos())
		w.c.openArrays(n.DPIImport, n.Args)
		if v := w.openMethod(n, n.Scope); v != nil {
			return v
		}
	case *ast.GenerateFor:
		hw := &nameWalker{c: w.c, scope: w.c.m.HeaderScope(w.scope, n)}
		if n.Init != nil {
			ast.Walk(hw, n.Init)
		}
		if n.Cond != nil {
			ast.Walk(hw, n.Cond)
		}
		if n.Step != nil {
			ast.Walk(hw, n.Step)
		}
		if n.Body != nil {
			ast.Walk(w, n.Body)
		}
		return nil
	case *ast.GateInstantiation:
		w.c.gateRules(w.scope, n)
		for i := range n.Instances {
			for _, t := range n.Instances[i].Terminals {
				w.c.note(w.scope, t)
			}
		}
		return nil
	case *ast.ElabTask:
		for _, a := range n.Args {
			w.c.bind(w.scope, a)
		}
		return nil
	case *ast.Let:
		w.c.letRules(w, n)
		return nil
	case *ast.DPIExport:
		if w.scope != nil && w.c.suppress == 0 {
			if w.c.exported == nil {
				w.c.exported = map[*Scope]map[string]bool{}
			}
			if w.c.exported[w.scope] == nil {
				w.c.exported[w.scope] = map[string]bool{}
			}
			if w.c.exported[w.scope][canonName(n.Name)] {
				w.c.set.Add(diag.Diagnostic{Code: diag.CodeDuplicateDeclaration, Clause: "35.7", Severity: diag.Error, Range: n.Pos(),
					Message: n.Name + " is exported twice"})
			}
			w.c.exported[w.scope][canonName(n.Name)] = true
			if sym := w.scope.Lookup(n.Name).Symbol; sym == nil || sym.Kind != SymFunction && sym.Kind != SymTask {
				w.c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "35.7", Severity: diag.Error, Range: n.Pos(),
					Message: "export names " + n.Name + ", which is not a " + n.Kind + " in this scope"})
			}
		}
		return nil
	case *ast.UDP:
		w.c.udpRules(n)
		return nil
	case *ast.Alias:
		w.c.aliasRules(w.scope, n)
		return nil
	case *ast.Import:
		w.c.importRules(w.scope, n)
		return nil
	case *ast.Bind:
		w.c.bindRules(w.scope, n)
		return nil
	case *ast.Specify:
		w.c.specifyRules(w.scope, n)
		return w
	case *ast.TimingCheck:
		w.c.timingCheckRules(w.scope, n)
		return nil
	case *ast.Config:
		w.c.configRules(n)
		return nil
	case *ast.Export:
		w.c.exportRules(w.scope, n)
		return nil
	case *ast.Defparam:
		w.c.defparamInGenerate(w.scope, n)
		return nil
	case *ast.ConstraintBlock:
		return nil
	case *ast.ContinuousAssign:
		w.c.driveStrength(n.Pos(), n.DriveStrength, "A.2.2.2")
		for i := range n.Assigns {
			w.c.note(w.scope, n.Assigns[i].LHS)
		}
		for i := range n.Assigns {
			a := &n.Assigns[i]
			w.c.noteAssignConcat(w.scope, a.LHS, a.RHS)
			if !implicitNetTarget(a.LHS) {
				w.c.bind(w.scope, a.LHS)
			}
			w.c.bind(w.scope, a.RHS)
		}
		for _, d := range n.Delay {
			w.c.bind(w.scope, d)
		}
		return nil
	case *ast.PortConnection:
		w.c.noteOperands(w.scope, n.ConnExpr)
		if n.ConnExpr != nil {
			if _, bare := n.ConnExpr.(*ast.Ident); !bare {
				w.c.bind(w.scope, n.ConnExpr)
			}
		}
		return nil
	case *ast.Checker:
		// A checker's own scope is not modelled, so its names are not checked.
		w.c.checkerRules(n)
		return nil
	case *ast.Instantiation:
		w.c.driveStrength(n.Pos(), n.Strength, "A.2.2.2")
		w.c.checkerInstance(n)
	case *ast.ExternContainer:
		// Its names are resolved where the module that takes them is.
		return nil
	case *ast.Class:
		w.c.baseIsClass(w.scope, n)
		for i := range n.ExtendsTypes {
			if et := &n.ExtendsTypes[i]; et.PackageQualifier == "" && et.Name != "" {
				w.c.fromPackage(w.scope, w.scope.Lookup(et.Name).Symbol, et.Position)
			}
		}
		// A class whose base cannot be found (a type parameter, a class in a
		// library that is not part of the compilation) inherits members this
		// check cannot see: say nothing about names inside it.
		if cs, ok := w.c.m.ScopeOf(n); ok && w.c.m.hasOpenBase(cs) {
			w.c.suppress++
			for _, d := range n.Body {
				ast.Walk(&nameWalker{c: w.c, scope: cs}, d)
			}
			w.c.suppress--
			return nil
		}
	case *ast.Clocking:
		w.c.clocking(w, n)
		return nil
	case *ast.Covergroup:
		w.c.covergroup(w, n)
		return nil
	case *ast.PropertyDecl:
		w.c.assertionRules(w.scope, n)
		w.c.assertionDecl(w, n, n.Ports, n.Decls, n.Body)
		return nil
	case *ast.SequenceDecl:
		w.c.assertionRules(w.scope, n)
		w.c.assertionDecl(w, n, n.Ports, n.Decls, n.Body)
		return nil
	case *ast.ConcurrentAssert:
		w.c.assertionRules(w.scope, n)
		return w
	case *ast.ValueRange, *ast.Streaming, *ast.WithRange:
		return w // the binder does not look inside these; their operands are ordinary expressions
	case *ast.SeqDelay, *ast.SeqRepeat, *ast.PropPrefix, *ast.PropIf, *ast.PropCase,
		*ast.ClockedProp, *ast.DisableIff, *ast.SeqMatch:
		// Assertion operators are not typed by the binder: look at their
		// operands, which are ordinary expressions.
		return w
	case *ast.Constraint:
		w.c.constraint(w, n)
		return nil
	case *ast.ConstraintForeach:
		w.c.constraintForeach(w, n)
		return nil
	case *ast.ConstraintExpr:
		if w.scope != nil && w.c.suppress == 0 {
			// A constraint compares values: an aggregate has no ordering (LRM 18.5).
			if _, ds := w.c.m.Query(w.scope, n.X); len(ds) > 0 {
				for _, d := range ds {
					if d.Code == diag.CodeIncompatibleTypes && strings.HasPrefix(d.Message, "cannot compare") {
						w.c.set.Add(d)
					}
				}
			}
		}
		return w
	case *ast.RandSequence:
		w.c.repeatedNames(n)
		w.c.randSequence(w, n)
		return nil
	case *ast.Parameter:
		w.c.declared[n] = true
		w.c.noteDeclConcat(w.scope, n.Name, n.DefaultExpr)
		w.c.typeParamCycle(w.scope, n)
		w.c.paramTypedefLater(w.scope, n)
		// A class localparam always takes its initializer (LRM 6.20.4).
		if w.scope != nil && w.scope.Kind == ScopeClass && w.c.suppress == 0 {
			if sym, ok := w.scope.Own(n.Name); ok && sym.Decl == n && ParamIsLocal(sym) {
				if d, bad := w.c.m.badClassDefault(w.scope, n); bad {
					w.c.set.Add(d)
				}
			}
		}
		if !n.IsSpecparam {
			w.c.noSpecparams(w.scope, n)
			w.c.noHierarchy(w.scope, n.DefaultExpr)
		}
		return w
	case *ast.Container:
		w.c.headerPorts(w.scope, n)
		w.c.programRules(n)
		w.c.clockingRules(n)
		w.c.timeRules(n.Body)
	case *ast.Port:
		w.c.constantDims(w.scope, n.Type.PackedDims, n.UnpackedDims)
		w.c.portType(w.scope, n)
		w.c.portRules(w.scope, n)
		if n.FromBody {
			return &nameWalker{c: w.c, scope: w.scope, fromBody: true}
		}
		return w
	case *ast.TypeAlias:
		w.c.constantDims(w.scope, n.Type.PackedDims)
		if n.Type.PackageQualifier == "" && namesUserType(&n.Type) {
			w.c.fromPackage(w.scope, w.scope.LookupAt(n.Type.Name, n.Type.Position).Symbol, n.Type.Position)
		}
		return w
	case *ast.TypeRef:
		w.c.checkTypeOperand(w.scope, n)
	case *ast.ExprStmt:
		w.c.valueAsStatement(w.scope, n)
	case *ast.Assign:
		w.c.noteAssignConcat(w.scope, n.LHS, n.RHS)
	case *ast.Arg:
		w.c.constantDims(w.scope, n.Type.PackedDims, n.UnpackedDims)
		if s := w.scope; len(n.UnpackedDims) > 0 {
			w.c.whereWritten(func(c *nameChecker) { c.sizeBound(s, n.UnpackedDims) })
		}
		w.c.typeName(w.scope, &n.Type)
		return w
	case *ast.Struct, *ast.Union, *ast.Modport, *ast.CoverPoint:
		if mp, ok := n.(*ast.Modport); ok {
			w.c.modportRules(w.scope, mp)
		}
		w.c.repeatedNames(n)
		// rand and randc qualify the members of an unpacked struct (LRM 18.4).
		var members []ast.Variable
		switch a := n.(type) {
		case *ast.Struct:
			members = a.Members
		case *ast.Union:
			members = a.Members
		}
		for i := range members {
			if w.c.aggMember == nil {
				w.c.aggMember = map[*ast.Variable]bool{}
			}
			w.c.aggMember[&members[i]] = true
		}
		if s, ok := w.c.m.ScopeOf(n); ok {
			w = &nameWalker{c: w.c, scope: s, fromBody: w.fromBody} // an enum is written in it
		}
		switch n.(type) {
		case *ast.Struct, *ast.Union:
			w.c.aggregateWhereWritten(w.scope, n.(ast.Decl))
		}
		return w
	case *ast.EnumMember:
		if !w.fromBody {
			w.c.declared[n] = true
		}
		return w
	case *ast.Enum:
		w.c.constantDims(w.scope, n.BaseType.PackedDims)
		w.c.typeName(w.scope, &n.BaseType)
		return w
	case *ast.Typedef:
		w.c.constantDims(w.scope, n.UnpackedDims)
		if s := w.scope; len(n.UnpackedDims) > 0 {
			w.c.whereWritten(func(c *nameChecker) { c.sizeBound(s, n.UnpackedDims) })
		}
		w.c.typedef(w.scope, n)
		w.c.selfReferenceRules(w.scope, n)
		if w.c.declared != nil {
			w.c.declared[n] = true
		}
		return w
	case *ast.ParamOverride:
		w.c.noHierarchy(w.scope, n.ValueExpr)
		return w
	case *ast.Nettype:
		w.c.nettypeRules(w.scope, n)
		return w
	case *ast.Variable:
		w.c.noteDeclConcat(w.scope, n.Name, n.InitialExpr)
		w.c.constantDims(w.scope, n.Type.PackedDims, n.UnpackedDims)
		if _, ok := unparen(n.InitialExpr).(*ast.AssignPattern); ok && w.c.aggMember[n] && w.c.suppress == 0 {
			// The default of a member of a struct (LRM 7.2.2), which is no
			// declaration of the scope for the statement check to come by.
			s := w.scope
			w.c.set.AddAll(w.c.m.whereWritten(checking(func(c *checker) { c.patternInit(s, n) }), false))
		}
		if dims := n.UnpackedDims; len(dims) > 0 {
			s := w.scope
			w.c.whereWritten(func(c *nameChecker) { c.sizeBound(s, dims) })
		}
		w.c.indexTypeRules(w.scope, n.UnpackedDims)
		w.c.netRules(w.scope, n)
		w.c.covergroupNew(w.scope, n)
		if (n.IsRand || n.IsRandC) && w.scope != nil && w.scope.Kind != ScopeClass && w.c.suppress == 0 && !w.c.aggMember[n] {
			w.c.set.Add(diag.Diagnostic{Code: diag.CodeClassRule, Clause: "18.4", Severity: diag.Error, Range: n.Pos(),
				Message: "rand and randc qualify class properties"})
		}
		w.c.declared[n] = true
		if n.TypeRefWithoutVar {
			w.c.warnf("6.23", n.Pos(), "%q is declared by a type reference without \"var\"", n.Name)
		}
		w.c.typeName(w.scope, &n.Type)
		return w
	case *ast.EventTerm:
		w.c.edgeTerm(w.scope, n)
		return nil
	case *ast.PatternBind, *ast.PatternWild:
		return nil // declares a name, or matches anything
	case *ast.PatternTagged, *ast.PatternStruct:
		return w // its constant parts are ordinary expressions
	case *ast.If:
		if n.Pattern == nil {
			break
		}
		// The subject and the else branch are outside the pattern's scope.
		if n.Cond != nil {
			ast.Walk(w, n.Cond)
		}
		ast.Walk(w, n.Pattern)
		inner := w
		if s, ok := w.c.m.ScopeOf(n); ok {
			inner = &nameWalker{c: w.c, scope: s}
		}
		if n.Guard != nil {
			ast.Walk(inner, n.Guard)
		}
		if n.Then != nil {
			ast.Walk(inner, n.Then)
		}
		if n.Else != nil {
			ast.Walk(w, n.Else)
		}
		return nil
	case *ast.CaseItem:
		if s, ok := w.c.m.ScopeOf(n); ok {
			// A pattern item: its pattern is matched against the subject
			// outside, its guard and body see the pattern's variables.
			for _, p := range n.Exprs {
				ast.Walk(w, p)
			}
			inner := &nameWalker{c: w.c, scope: s}
			if n.Guard != nil {
				ast.Walk(inner, n.Guard)
			}
			if n.Body != nil {
				ast.Walk(inner, n.Body)
			}
			return nil
		}
	case ast.Expr:
		w.c.genBlockSelects(w.scope, n)
		w.c.bind(w.scope, n)
		return nil
	}
	if s, ok := w.c.m.ScopeOf(n); ok {
		return &nameWalker{c: w.c, scope: s}
	}
	return w
}

// implicitNetTarget reports whether the target of a continuous assignment may
// name an undeclared net: a bare identifier, or a concatenation of them.
func implicitNetTarget(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return true
	case *ast.Paren:
		return implicitNetTarget(e.X)
	case *ast.Concat:
		for _, el := range e.Elems {
			if !implicitNetTarget(el) {
				return false
			}
		}
		return len(e.Elems) > 0
	}
	return false
}

// randSequence checks a randsequence: every production a rule uses must be
// declared by the sequence, and the code blocks and expressions are resolved
// with the productions, the production's arguments and the block's own
// variables in scope (LRM 18.17).
func (c *nameChecker) randSequence(w *nameWalker, n *ast.RandSequence) {
	prods := map[string]bool{}
	arity := map[string]int{}
	for i := range n.Productions {
		prods[canonName(n.Productions[i].Name)] = true
		arity[canonName(n.Productions[i].Name)] = len(n.Productions[i].Args)
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if it, ok := x.(*ast.RandItem); ok && !prods[canonName(it.Name)] {
			c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "18.17", Severity: diag.Error, Range: it.Pos(),
				Message: "production " + it.Name + " is not declared in this randsequence"})
		} else if ok && len(it.Args) > arity[canonName(it.Name)] {
			c.set.Add(diag.Diagnostic{Code: diag.CodeArgumentCount, Clause: "18.17.7", Severity: diag.Error, Range: it.Pos(),
				Message: "production " + it.Name + " takes " + strconv.Itoa(arity[canonName(it.Name)]) + " argument(s), not " + strconv.Itoa(len(it.Args)) + ""})
		}
		return true
	})
	if n.Start != "" && !prods[canonName(n.Start)] {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "18.17", Severity: diag.Error, Range: n.Pos(),
			Message: "production " + n.Start + " is not declared in this randsequence"})
	}
	w = &nameWalker{c: c, scope: c.m.within(w.scope, n)}
	saved := c.ignore
	defer func() { c.ignore = saved }()
	for i := range n.Productions {
		prod := &n.Productions[i]
		c.ignore = map[string]bool{}
		for k := range saved {
			c.ignore[canonName(k)] = true
		}
		for k := range prods {
			c.ignore[canonName(k)] = true
		}
		for _, a := range prod.Args {
			c.ignore[canonName(a.Name)] = true
		}
		ast.Inspect(prod, func(x ast.Node) bool {
			if code, ok := x.(*ast.RandCode); ok {
				for _, d := range code.Decls {
					if v, ok := d.(*ast.Variable); ok {
						c.ignore[canonName(v.Name)] = true
					}
				}
			}
			return true
		})
		in := &nameWalker{c: c, scope: c.m.within(w.scope, prod)}
		for r := range prod.Rules {
			ast.Walk(in, &prod.Rules[r])
		}
	}
}

// openMethod walks an out-of-block method of a class whose base cannot be
// found as the class itself is walked: saying nothing about the names in it,
// which may be inherited. It returns nil for any other method, which the
// caller walks as usual.
func (w *nameWalker) openMethod(n ast.Node, class string) ast.Visitor {
	if class == "" || w.opened {
		return nil
	}
	csym := w.c.m.classOf(w.scope.Lookup(class).Symbol, 0)
	if csym == nil || csym.Child == nil || !w.c.m.hasOpenBase(csym.Child) {
		return nil
	}
	w.c.suppress++
	ast.Walk(&nameWalker{c: w.c, scope: w.scope, opened: true}, n)
	w.c.suppress--
	return skipChildren{}
}

// skipChildren is a visitor that visits nothing, for a node already walked.
type skipChildren struct{}

func (skipChildren) Visit(ast.Node) ast.Visitor { return nil }

// hasOpenBase reports whether the class that cs opens, or one of its base
// classes, extends something that does not resolve to a class declaration.
// A chain that reaches a cycle of bases (an error, LRM 8.13), or that is
// longer than the checks that walk it follow (baseChainLimit classes), counts
// as open too, so that what those checks do not see is not reported missing.
// The model works it out for its own classes when it is built (see
// findBases).
func (m *Model) hasOpenBase(cs *Scope) bool {
	if _, ok := m.bases[cs]; ok {
		return m.openBase[cs]
	}
	for k, n := cs, 0; k != nil && n < baseChainLimit; n++ {
		if open, end := m.openStep(k); end {
			return open
		}
		k = m.superScope(k)
	}
	return true
}

// mayInherit reports whether name, which means sym where it is written at at in
// scope s, may be a member of a class around it instead: one inside the scope
// of sym with an open base (see hasOpenBase), whose members come before what is
// around the class (LRM 8.25, 23.9). What sym is says nothing about the name
// then.
func (m *Model) mayInherit(s *Scope, name string, at ast.Position, sym *Symbol) bool {
	from := s
	for n := 0; s != nil && s != sym.Scope && n < 10000; s, n = s.Parent, n+1 {
		if s.Kind != ScopeClass || !m.hasOpenBase(s) {
			continue
		}
		for in := from; in != s; in = in.Parent {
			if r, ok := in.imported(name, 0, &at); ok && r.Symbol == sym {
				return false
			}
		}
		for k, i := m.superScope(s), 0; k != nil && i < baseChainLimit; k, i = m.superScope(k), i+1 {
			if k == sym.Scope {
				return false
			}
		}
		return true
	}
	return false
}

// openStep is what hasOpenBase learns from the class scope k alone: whether
// the chain ends at k (end), and then whether it is open.
func (m *Model) openStep(k *Scope) (open, end bool) {
	cl, ok := k.Node.(*ast.Class)
	switch {
	case !ok || cl.Extends == "":
		return false, true
	case m.superScope(k) == nil:
		return true, true
	}
	return false, false
}

// constraint resolves the names of a class constraint block: against the
// class that declares it, which for "constraint C::name { ... }" written
// outside the class is C (LRM 18.5, 18.5.1).
func (c *nameChecker) constraint(w *nameWalker, n *ast.Constraint) {
	scope := w.scope
	if n.Scope == "" && scope != nil && scope.Kind != ScopeClass && c.suppress == 0 {
		c.set.Add(diag.Diagnostic{Code: diag.CodeClassRule, Clause: "18.5", Severity: diag.Error, Range: n.Pos(),
			Message: "a constraint belongs in a class"})
	}
	if n.Scope != "" {
		csym := c.m.classOf(scope.Lookup(n.Scope).Symbol, 0)
		if csym == nil || csym.Child == nil {
			return
		}
		scope = csym.Child
		if cl, ok := csym.Decl.(*ast.Class); ok && c.suppress == 0 {
			declared := false
			for _, d := range cl.Body {
				if k, ok := d.(*ast.Constraint); ok && ident.Same(k.Name, n.Name) && k.Prototype {
					declared = true
				}
			}
			if !declared && !c.m.hasOpenBase(csym.Child) {
				c.set.Add(diag.Diagnostic{Code: diag.CodeClassRule, Clause: "18.5.1", Severity: diag.Error, Range: n.Pos(),
					Message: "class " + n.Scope + " declares no constraint prototype " + n.Name + ""})
			}
		}
	}
	if scope == nil {
		return
	}
	if c.m.hasOpenBase(scope) {
		c.suppress++
		defer func() { c.suppress-- }()
	}
	cw := &nameWalker{c: c, scope: c.m.within(scope, n)}
	for _, it := range n.Items {
		ast.Walk(cw, it)
	}
}

// constraintForeach resolves "foreach (arr[i, j]) body": the array in the
// enclosing scope, the body with the loop variables in scope (LRM 18.5.8).
func (c *nameChecker) constraintForeach(w *nameWalker, n *ast.ConstraintForeach) {
	if n.Array != nil {
		ast.Walk(w, n.Array)
	}
	saved := c.ignore
	c.ignore = map[string]bool{}
	for k := range saved {
		c.ignore[canonName(k)] = true
	}
	for _, v := range n.Vars {
		if v != "" {
			c.ignore[canonName(v)] = true
		}
	}
	if n.Body != nil {
		ast.Walk(&nameWalker{c: c, scope: c.m.within(w.scope, n)}, n.Body)
	}
	c.ignore = saved
}

// assertionDecl resolves the names of a property or sequence body. Its formal
// arguments and local variables are in scope inside it (LRM 16.8, 16.12).
func (c *nameChecker) assertionDecl(w *nameWalker, decl ast.Decl, ports []ast.Arg, decls []ast.Decl, body ast.Expr) {
	saved := c.ignore
	c.ignore = map[string]bool{}
	for k := range saved {
		c.ignore[canonName(k)] = true
	}
	c.m.enumNames(decl, c.ignore)
	savedNames := c.assertionNames
	c.assertionNames = map[string]bool{}
	for _, p := range ports {
		c.ignore[canonName(p.Name)] = true
		c.assertionNames[canonName(p.Name)] = p.Local
	}
	for _, d := range decls {
		if v, ok := d.(*ast.Variable); ok {
			c.ignore[canonName(v.Name)] = true
			c.assertionNames[canonName(v.Name)] = true
		}
	}
	if body != nil {
		ast.Walk(w, body)
		c.localVariableCalls(body)
	}
	// The declaration assignment of an assertion variable may call one of
	// these too, "int y = 1, z = y(1);", but only one declared before it: it
	// "may refer to a previously declared local variable" (LRM 16.10), and a
	// name not yet declared is resolved upward (LRM 16.8.2). A sequence or
	// property is not a scope searched to its end (LRM 23.9, 26.3), so a
	// later local does not hide an outer function. The formal arguments come
	// first. The assignment's other names are not checked here.
	c.assertionNames = map[string]bool{}
	for _, p := range ports {
		c.assertionNames[canonName(p.Name)] = p.Local
	}
	for _, d := range decls {
		if v, ok := d.(*ast.Variable); ok {
			if v.InitialExpr != nil {
				c.localVariableCalls(v.InitialExpr)
			}
			c.assertionNames[canonName(v.Name)] = true
		}
	}
	c.ignore = saved
	c.assertionNames = savedNames
}

// localVariableCalls reports each call in body, a sequence or property's body
// or the declaration assignment of one of its assertion variables, of one of
// its local variables or local variable formal arguments: a local variable
// is a value, not a task or function (LRM 13.5, 16.8.2, 16.10). A formal
// argument that is not one is left alone, as its actual is substituted for it
// (LRM 16.8).
func (c *nameChecker) localVariableCalls(body ast.Expr) {
	ast.Inspect(body, func(x ast.Node) bool {
		if call, ok := x.(*ast.Call); ok {
			if id, ok := call.Func.(*ast.Ident); ok && c.assertionNames[canonName(id.Name)] {
				c.set.Add(notCallableDiag(call))
			}
		}
		return true
	})
}

// covergroup resolves the names of a covergroup. Its formal arguments, the
// labels of its coverpoints and crosses, its bins and the "item" of a with
// clause are in scope inside it, and binsof/intersect are part of the language
// (LRM 19).
func (c *nameChecker) covergroup(w *nameWalker, n *ast.Covergroup) {
	c.coverageRules(w.scope, n)
	c.coverage++
	defer func() { c.coverage-- }()
	saved := c.ignore
	c.ignore = map[string]bool{"item": true, "binsof": true, "intersect": true}
	for k := range saved {
		c.ignore[canonName(k)] = true
	}
	for _, p := range n.Ports {
		c.ignore[canonName(p.Name)] = true
	}
	for _, p := range n.SamplePorts {
		c.ignore[canonName(p.Name)] = true
	}
	ast.Inspect(n, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.CoverPoint:
			if x.Name != "" {
				c.ignore[canonName(x.Name)] = true
			}
		case *ast.CoverCross:
			if x.Name != "" {
				c.ignore[canonName(x.Name)] = true
			}
		case *ast.CoverBin:
			if x.Name != "" {
				c.ignore[canonName(x.Name)] = true
			}
		}
		return true
	})
	// Its names are looked up from the covergroup's own scope, where the
	// coverpoint labels of "binsof(cp.bin)" are declared: from the enclosing
	// design element a "cp.bin" would look like an upward reference (LRM 23.8).
	if s, ok := c.m.ScopeOf(n); ok {
		w = &nameWalker{c: c, scope: s}
	}
	if n.Event != nil {
		ast.Walk(w, n.Event)
	}
	for _, it := range n.Items {
		ast.Walk(w, it)
	}
	c.ignore = saved
}

// clocking resolves the names of a clocking block: its event, and each signal
// it lists, which is either given an expression or is a signal of the
// enclosing scope that the block samples or drives (LRM 14.3).
func (c *nameChecker) clocking(w *nameWalker, n *ast.Clocking) {
	if n.Event != nil {
		ast.Walk(w, n.Event)
	}
	for i := range n.Items {
		for _, s := range n.Items[i].Signals {
			switch {
			case s.Expr != nil:
				c.bind(w.scope, s.Expr)
			case w.scope != nil && w.scope.Lookup(s.Name).Symbol == nil:
				c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "14.3", Severity: diag.Error, Range: s.Pos(),
					Message: "\"" + s.Name + "\" is not declared"})
			}
		}
	}
}

// scopeTasks are the system tasks that take a module or instance as such (LRM
// 20, 21).
var scopeTasks = map[string]bool{
	"$dumpvars": true, "$dumpports": true, "$dumpportsoff": true, "$dumpportson": true,
	"$dumpportsall": true, "$dumpportslimit": true, "$dumpportsflush": true,
	"$printtimescale": true, "$timeunit": true, "$timeprecision": true, "$scale": true, "$asserton": true, "$assertoff": true, "$assertkill": true,
	"$assertcontrol": true, "$assertpasson": true, "$assertpassoff": true,
	"$assertfailon": true, "$assertfailoff": true, "$assertnonvacuouson": true,
	"$assertvacuousoff": true, "$sdf_annotate": true, "$list": true, "$scope": true,
	"$showscopes": true, "$showvars": true, "$coverage_control": true,
	"$coverage_get": true, "$coverage_get_max": true, "$coverage_merge": true,
	"$coverage_save": true,
}

// notAType reports whether sym, found by the name written as a type, is a value.
// One declared only afterwards, or by this very declaration ("T T;"), is not
// what the name meant there.
func notAType(sym *Symbol, t *ast.Type) bool {
	if at := sym.Decl.Pos(); at.File == t.Position.File && before(t.Position, at) {
		return false
	}
	switch sym.Kind {
	case SymEnumMember, SymGenvar, SymParameter:
		return true
	case SymVariable, SymNet:
		v, ok := sym.Decl.(*ast.Variable)
		return ok && !sameName(v.Type.Name, t.Name)
	}
	return false
}

// baseIsClass reports a class that extends the name of a design element, or of
// a value (LRM 8.13). A name that nothing declares is let be: see hasOpenBase.
func (c *nameChecker) baseIsClass(s *Scope, cl *ast.Class) {
	if s == nil || c.suppress > 0 || cl.Extends == "" || strings.ContainsAny(cl.Extends, ":.#") {
		return
	}
	if len(cl.ExtendsTypes) > 0 && cl.ExtendsTypes[0].PackageQualifier != "" {
		// "pk::C" is C of the package, whatever else is called C here. One that
		// is no type is reported as such where the name is read.
		return
	}
	what := ""
	if sym := s.Lookup(cl.Extends).Symbol; sym != nil {
		switch sym.Kind {
		case SymVariable, SymNet, SymEnumMember, SymGenvar, SymParameter:
			what = sym.Kind.String()
		}
	} else if def, ok := c.m.comp.Lookup(cl.Extends); ok && def.Kind == DefModule {
		what = "module"
	}
	if what != "" {
		c.set.Add(diag.Diagnostic{Code: diag.CodeClassRule, Clause: "8.13", Severity: diag.Error, Range: cl.Pos(),
			Message: fmt.Sprintf("class %q extends %q, which is a %s, not a class", cl.Name, cl.Extends, what)})
	}
}

// declaredInClass reports an out-of-block method, "function C::f", that C does
// not declare extern (LRM 8.24).
func (c *nameChecker) declaredInClass(s *Scope, class, name string, prototype bool, at ast.Position) {
	if class == "" || prototype || s == nil || c.suppress > 0 {
		return
	}
	csym := c.m.classOf(s.Lookup(class).Symbol, 0)
	if csym == nil || csym.Child == nil {
		return
	}
	if _, ok := csym.Child.syms[key(name)]; !ok {
		c.set.Add(diag.Diagnostic{Code: diag.CodeClassRule, Clause: "8.24", Severity: diag.Error, Range: at,
			Message: fmt.Sprintf("class %q declares no method %q for this definition", class, name)})
	}
}

func needsArguments(fn *ast.Function) bool {
	for i := range fn.Args {
		if fn.Args[i].DefaultExpr == nil {
			return true
		}
	}
	return false
}

// valueAsStatement reports a variable, net, constant or other value written as
// a statement of its own: only calls are statements (LRM A.6.4).
func (c *nameChecker) valueAsStatement(s *Scope, n *ast.ExprStmt) {
	id, ok := n.X.(*ast.Ident)
	if !ok || s == nil || c.suppress > 0 || strings.HasPrefix(id.Name, "$") || c.isImplicit(s, id.Name) {
		return
	}
	if sym := s.Lookup(id.Name).Symbol; sym != nil {
		switch sym.Kind {
		case SymVariable, SymNet, SymParameter, SymEnumMember, SymGenvar:
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "A.6.4", Severity: diag.Error, Range: id.Pos(),
				Message: fmt.Sprintf("%q is a value and not a statement", id.Name)})
		}
	}
}

// portType reports the type of a port that nothing declares. A port may also
// be of an interface, "bus.master b", so a name that is a design element is
// let be.
func (c *nameChecker) portType(s *Scope, p *ast.Port) {
	if p.Type.Name == "" || p.Type.Inline != nil {
		return
	}
	if _, ok := c.m.comp.Lookup(p.Type.Name); ok && namesUserType(&p.Type) {
		return
	}
	c.typeName(s, &p.Type)
}

// objectNames is the names that belong to the object of the call "obj.randomize()
// with { ... }" inside its constraints (LRM 18.7). With open there may be others,
// of a class that is not known.
func (c *nameChecker) objectNames(s *Scope, call *ast.Call) (own map[string]bool, open bool) {
	own = map[string]bool{}
	for _, a := range call.Args {
		if id, ok := a.(*ast.Ident); ok {
			own[canonName(id.Name)] = true // "with (x)" names what is constrained
		}
	}
	if f, ok := call.Func.(*ast.MemberSelect); ok {
		b, _ := c.m.Query(s, f.X)
		cl, isClass := (*Class)(nil), false
		if b != nil {
			cl, isClass = Resolve(b.Type()).(*Class)
		}
		cs := (*Scope)(nil)
		if isClass {
			cs = c.m.newBinder(s).scopeOfClass(cl)
		}
		if cs == nil || c.m.hasOpenBase(cs) {
			open = true
		}
		for _, name := range []string{"randomize", "rand_mode", "constraint_mode", "srandom", "get_randstate", "set_randstate", "pre_randomize", "post_randomize"} {
			own[canonName(name)] = true // the methods every class has (LRM 18.6)
		}
		if restricted := call.With != nil || len(call.WithVars) > 0; restricted {
			// "with (a, b) { ... }": only names that begin with a listed
			// identifier resolve into the object's class; all others
			// resolve in the scope of the call (LRM 18.7), so neither the
			// class's other names nor a base it cannot see hide them.
			// Whether "with ()", with no identifier_list in the
			// parentheses, is restricted the LRM leaves unclear; it is
			// read as unrestricted, as slang does.
			open = false
			for _, v := range append([]ast.Expr{call.With}, call.WithVars...) {
				if id, ok := unparen(v).(*ast.Ident); ok {
					own[canonName(id.Name)] = true
				}
			}
		} else {
			for k, i := cs, 0; k != nil && i < baseChainLimit; k, i = c.m.superScope(k), i+1 {
				for _, sym := range k.Symbols() {
					own[canonName(sym.Name)] = true
				}
			}
		}
	}
	return own, open
}

// inlineConstraints checks the names in the constraints of "obj.randomize()
// with { ... }". There the object's own members come first (LRM 18.7), so what
// the class has is let be and only the rest must be declared.
func (c *nameChecker) inlineConstraints(s *Scope, e ast.Expr) {
	ast.Inspect(e, func(x ast.Node) bool {
		call, ok := x.(*ast.Call)
		if !ok || call.Constraints == nil {
			return true
		}
		own, open := c.objectNames(s, call)
		saved := c.ignore
		c.ignore = map[string]bool{}
		for k, v := range saved {
			c.ignore[canonName(k)] = v
		}
		for k := range own {
			c.ignore[canonName(k)] = true
		}
		if open {
			c.suppress++
		}
		object := ObjectInlineConstraints(s, call)
		if object {
			c.objectConstraints++
		}
		cw := &nameWalker{c: c, scope: c.m.within(s, call.Constraints)}
		for _, it := range call.Constraints.Items {
			ast.Walk(cw, it)
			// "local::x" is x of the scope of the call (LRM 18.7.1).
			ast.Inspect(it, func(y ast.Node) bool {
				if sn, ok := y.(*ast.ScopedName); ok && c.suppress == 0 {
					if path, isPath := scopedPath(sn); isPath && len(path) == 2 && path[0] == "local" && s.Lookup(path[1]).Symbol == nil && !c.isImplicit(s, path[1]) {
						c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "18.7.1", Severity: diag.Error, Range: sn.Pos(),
							Message: fmt.Sprintf("%q is not declared", path[1])})
					}
				}
				return true
			})
		}
		if open {
			c.suppress--
		}
		if object {
			c.objectConstraints--
		}
		c.ignore = saved
		return true
	})
}

// valueNames walks an expression once for two mistakes in how its names are
// used. A module, or an instance of one, named where a value is wanted only
// leads to something in it (LRM 23.6), except to a system task that takes a
// scope, "$dumpvars(0, top)": hier says whether that is looked for here. A
// function named without parentheses that has arguments it needs (LRM 13.3) is
// the other; with none to give, the parentheses may go.
func (c *nameChecker) valueNames(s *Scope, e ast.Expr, hier bool) {
	if c.suppress > 0 {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.MemberSelect:
			if r := rootSelect(x); r != nil {
				c.m.modportMember(&c.set, s, r)
			}
			// The way to something; a value it starts from is still read, and
			// so are the indexes on the way.
			if id := rootIdent(x); id != nil && hier && !c.isImplicit(s, id.Name) && !c.ignore[canonName(id.Name)] {
				res := s.Lookup(id.Name)
				c.fromPackage(s, res.Symbol, id.Pos())
				c.importedAfterUse(s, id.Name, id.Pos(), res)
				if sym := res.Symbol; sym != nil && c.usedAbove(s, id, sym) {
					c.set.Add(usedBefore(id))
				}
				c.selectIndexes(s, x, hier)
			}
			return false
		case *ast.ParameterizedName:
			if !hier {
				return true
			}
			// Binding "C#(v)::q" reads v only for the values of the class, so
			// v is an expression to check of its own, as in the type "C#(v)".
			if x.Scope != nil {
				c.valueNames(s, x.Scope, hier)
			}
			c.listValues(s, x)
			return false
		case *ast.ScopedName:
			if id, ok := x.Scope.(*ast.Ident); ok {
				// The package of "pk::x" is no use of a variable pk (LRM 3.13).
				sym := s.Lookup(id.Name).Symbol
				return sym == nil || !isValueKind(sym.Kind)
			}
		case *ast.Enum:
			c.membersInOrder(s, x)
		case *ast.PatternItem:
			c.valueNames(s, x.Value, hier) // the key names a member, not a value
			return false
		case *ast.Call:
			// The arguments of a method may name things of the object, such as
			// the iterator of "q.find(i) with (...)" or the properties given to
			// randomize, and so may what follows "with".
			argsHier := hier
			switch f := x.Func.(type) {
			case *ast.Ident:
				argsHier = hier && !scopeTasks[f.Name] && f.Name != "randomize"
			case *ast.MemberSelect:
				argsHier = false
			case *ast.ScopedName:
				argsHier = hier && x.With == nil && x.Constraints == nil
			}
			for _, a := range x.Args {
				c.valueNames(s, a, argsHier)
			}
			if x.With != nil {
				c.valueNames(c.m.within(s, x), x.With, false)
			}
			if id, ok := x.Func.(*ast.Ident); !ok {
				if fn, ok := x.Func.(*ast.ScopedName); ok && hier {
					// "C#(v)::f()": see above.
					ast.Inspect(fn, func(y ast.Node) bool {
						pn, ok := y.(*ast.ParameterizedName)
						if ok {
							c.listValues(s, pn)
						}
						return !ok || pn.Scope != nil
					})
				}
				c.valueNames(s, x.Func, false)
			} else {
				c.fromPackage(s, s.Lookup(id.Name).Symbol, id.Pos())
			}
			return false
		case *ast.Ident:
			if strings.HasPrefix(x.Name, "$") || c.isImplicit(s, x.Name) || c.ignore[canonName(x.Name)] {
				return true
			}
			res := s.Lookup(x.Name)
			if mayHide(res) {
				res = c.typeRef(s, x.Name, x.Pos())
			}
			c.fromPackage(s, res.Symbol, x.Pos())
			if hier {
				c.importedAfterUse(s, x.Name, x.Pos(), res)
			}
			if hier && res.Symbol != nil && c.usedAbove(s, x, res.Symbol) {
				c.set.Add(usedBefore(x))
			}
			if hier {
				var def *Definition
				switch {
				case res.Symbol == nil && len(res.Ambiguous) == 0:
					def, _ = c.m.comp.Lookup(x.Name)
				case res.Symbol != nil && res.Symbol.Kind == SymInstance:
					def, _ = c.m.comp.Lookup(res.Symbol.Target)
				}
				if def != nil && def.Kind == DefModule {
					c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "23.6", Severity: diag.Error, Range: x.Pos(),
						Message: fmt.Sprintf("%q is a module or an instance of one, not a value", x.Name)})
				}
			}
			if res.Symbol != nil && res.Symbol.Kind == SymFunction {
				if fn, ok := res.Symbol.Decl.(*ast.Function); ok && needsArguments(fn) && !within(s, res.Symbol, fn) {
					c.set.Add(diag.Diagnostic{Code: diag.CodeArgumentCount, Clause: "13.3", Severity: diag.Error, Range: x.Pos(),
						Message: fmt.Sprintf("function %q needs arguments, so it needs parentheses", x.Name)})
				}
			}
		}
		return true
	})
}

// membersInOrder reports a value in the enum e, written in scope s, that reads a
// member of e not declared before it (see beforeMember), also where other names
// may be of an object that is not known here.
func (c *nameChecker) membersInOrder(s *Scope, e *ast.Enum) {
	s = c.m.enumScope(s, e)
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && c.suppress == 0 {
			if sym := s.valueAt(id.Name, id.Pos(), id); sym != nil && sym.Owner == ast.Node(e) && beforeMember(sym, id) {
				c.set.Add(usedBefore(id))
			}
		}
		return true
	})
}

// listValues checks each value of the list of e, "C#(v)", as an expression.
func (c *nameChecker) listValues(s *Scope, e *ast.ParameterizedName) {
	for i := range e.Overrides {
		c.bind(s, e.Overrides[i].ValueExpr)
	}
}

// within reports whether s is inside the function fn, which sym declares,
// or inside its out-of-block body: there its name is its result (LRM 13.4.1).
func within(s *Scope, sym *Symbol, fn *ast.Function) bool {
	for k := s; k != nil; k = k.Parent {
		if k.Node == ast.Node(fn) {
			return true
		}
		// The out-of-block body of the method sym declares (LRM 8.24).
		if body, ok := k.Node.(*ast.Function); ok && body.Scope != "" && sameName(body.Name, fn.Name) &&
			sym.Scope != nil && sym.Scope.Kind == ScopeClass && sameName(sym.Scope.Name, lastSegment(body.Scope)) {
			return true
		}
	}
	return false
}

// checkNestedTypeOperands follows type references throughout an expression
// (LRM 6.23), including call receivers that valueNames skips when checking
// a member access. A with clause alone sees the iterator (LRM 7.12).
func (c *nameChecker) checkNestedTypeOperands(s *Scope, e ast.Expr) {
	if c.suppress > 0 || e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.TypeRef:
			c.checkDynamicElement(s, x)
		case *ast.ConstraintBlock:
			return false // inlineConstraints walks these in their own scope
		case *ast.Call:
			if x.With != nil && x.Constraints == nil {
				c.checkNestedTypeOperands(s, x.Func)
				inner := c.m.within(s, x)
				bound, _ := c.m.Query(s, x)
				if call, ok := bound.(*BCall); ok && call.Iter != nil {
					inner = call.Iter.Scope
				}
				c.checkNestedTypeOperands(inner, x.With)
				return false
			}
		}
		return true
	})
}

// checkTypeOperand checks the references in type(...) without evaluating
// the operand or reading the selected element (LRM 6.23).
func (c *nameChecker) checkTypeOperand(s *Scope, t *ast.TypeRef) {
	if s == nil || c.suppress > 0 || t.X == nil {
		return
	}
	c.checkDynamicElement(s, t)
	ast.Inspect(t.X, func(x ast.Node) bool {
		ms, ok := x.(*ast.MemberSelect)
		if !ok {
			return true
		}
		root := ms.X
		for {
			switch r := root.(type) {
			case *ast.MemberSelect:
				root = r.X
				continue
			case *ast.Index:
				root = r.X
				continue
			case *ast.Paren:
				root = r.X
				continue
			}
			break
		}
		if id, ok := root.(*ast.Ident); ok && !c.isImplicit(s, id.Name) {
			if sym := s.Lookup(id.Name).Symbol; sym != nil && !isValueKind(sym.Kind) {
				c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "6.23", Severity: diag.Error, Range: ms.Pos(),
					Message: "a type() operand cannot contain a hierarchical name"})
				return false
			}
			if sym := s.Lookup(id.Name).Symbol; sym == nil {
				if _, isDef := c.m.comp.Lookup(id.Name); isDef {
					c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "6.23", Severity: diag.Error, Range: ms.Pos(),
						Message: "a type() operand cannot contain a hierarchical name"})
					return false
				}
			}
		}
		return true
	})
}

func (c *nameChecker) checkDynamicElement(s *Scope, t *ast.TypeRef) {
	if s == nil || t.X == nil {
		return
	}
	if e, _ := c.m.Query(s, t.X); referencesDynamicElement(e) {
		c.set.Add(dynamicElementError(t))
	}
}

func dynamicElementError(t *ast.TypeRef) diag.Diagnostic {
	return diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "6.23", Severity: diag.Error, Range: t.X.Pos(),
		Message: "a type() operand cannot refer to an element of a dynamic object"}
}
