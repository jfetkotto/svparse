package elab

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkAssignments reports an assignment (continuous, procedural or an
// initializer) whose right side cannot be assigned to its left, or can only
// with a cast (LRM 6.22.3, 6.22.4, 7.6), and checks what surrounds it:
// comparisons between incompatible types, tagged-union members, member
// selects, hierarchical names and the direction of part-selects. Sizes and element types depend on parameters, and a
// generate branch may be there only for some of their values, so this is
// decided per elaborated node and not when the module is first read.
//
// It reports nothing it is not sure of: a side whose type the binder cannot
// work out, and a right side that takes its type from its target (a pattern,
// "new", a concatenation into an unpacked array, a streaming concatenation),
// are left alone.
func (e *elaborator) checkAssignments(d *Design) {
	analysed := map[string]bool{}
	sp := &specs{seen: map[string]bool{}}
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		key := n.SpecializationKey()
		if key != "" && analysed[key] {
			return true
		}
		if e.replay(passAssignments, key) {
			analysed[key] = true
			// Its findings are kept, but the classes it names are found
			// again: their checks are not.
			c := &assignChecker{e: e, inst: e.model.NewInstance(e.nodeEnv(n)), specs: sp}
			for _, decl := range nodeBody(n) {
				c.noteTypes(n.Scope, decl)
			}
			return true
		}
		e.capture()
		c := &assignChecker{e: e, inst: e.model.NewInstance(e.nodeEnv(n)), specs: sp, node: n}
		for _, decl := range nodeBody(n) {
			c.walk(n.Scope, decl)
		}
		// One that names something elsewhere in the design is its own case.
		if key != "" && !c.inst.UsedHierarchy() {
			analysed[key] = true
			e.store(passAssignments, key, n)
		}
		e.capturing = false
		return true
	})
	e.checkOutsideDesign(sp)
	e.checkSpecializations(sp)
}

// nodeEnv is a scratch environment for checking n, so the types worked out for
// the check are not kept with the design; parameter values still come from the
// instance's own.
func (e *elaborator) nodeEnv(n *Node) *sema.Env {
	env := e.newEnv(n.Env.Params, n.Env.Vars, n.Env.Types)
	env.Instance = instanceEnv(n.Env)
	env.Interface, env.Hierarchy, env.Missing = n.Env.Interface, n.Env.Hierarchy, n.Env.Missing
	return env
}

// checkOutsideDesign checks the assignments that no instance elaborates: those
// of packages and of the compilation unit, functions, tasks and classes
// included (LRM 26.2, 3.12.1). Nothing there depends on an instance's
// parameters, so one environment does for all.
func (e *elaborator) checkOutsideDesign(sp *specs) {
	c := &assignChecker{e: e, inst: e.model.NewInstance(e.newEnv(nil, nil, nil)), specs: sp}
	for _, f := range e.comp.Files() {
		if e.cancelled() {
			return
		}
		us, _ := e.model.UnitScope(f.Path)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.Package:
				if ps, ok := e.model.ScopeOf(d); ok {
					for _, item := range d.Body {
						c.walk(ps, item)
					}
				}
			case *ast.Container, *ast.UDP, *ast.ExternContainer, *ast.Config, *ast.Bind:
				// Elaborated where it is instantiated, or nothing to check.
			default:
				if us != nil {
					c.walk(us, decl)
				}
			}
		}
	}
}

// nodeBody is the declarations a node elaborates.
func nodeBody(n *Node) []ast.Decl {
	if x, ok := n.Decl.(*ast.GenerateBlock); ok {
		return x.Body
	}
	if n.Def != nil {
		if c, ok := n.Def.Decl.(*ast.Container); ok {
			return c.Body
		}
	}
	return nil
}

type assignChecker struct {
	e    *elaborator
	inst *sema.Instance
	// specs collects the parameterized classes named, and spec is the one
	// whose body this checker checks, if any (see classspec.go).
	specs *specs
	spec  *ast.Class
	// node is the instance or block checked, if any: its instances give
	// the parameter values virtualInterfaceParams compares.
	node *Node
}

// walk checks the assignments under root, which is in scope s. Names are
// looked up in the innermost scope that encloses them.
func (c *assignChecker) walk(s *sema.Scope, root ast.Node) {
	switch root.(type) {
	case *ast.Function, *ast.Task, *ast.Class, ast.Stmt:
		if own, ok := c.e.model.ScopeOf(root); ok {
			s = own // a subroutine, class or block's own names
		}
	}
	ast.Inspect(root, func(x ast.Node) bool {
		if x != root {
			if inner, ok := c.e.model.ScopeOf(x); ok && inner != s {
				switch x.(type) {
				case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
					return false
				}
				c.walk(inner, x)
				return false
			}
		}
		switch x := x.(type) {
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
			return false // elaborated as nodes of their own
		case *ast.Class:
			// A class with parameters is a type per specialization: its
			// body is checked with their values (see classspec.go).
			c.noteType(s, x)
			return len(x.Params) == 0 || x == c.spec
		case *ast.Arg, *ast.TypeAlias, *ast.TypeExpr:
			c.noteType(s, x)
		case *ast.ExprStmt:
			if x.X != nil {
				_, ds := c.inst.Bind(s, x.X)
				c.operands(ds)
			}
		case *ast.Return:
			if x.Value != nil {
				_, ds := c.inst.Bind(s, x.Value)
				c.operands(ds)
			}
		case *ast.If:
			if x.Cond != nil {
				_, ds := c.inst.Bind(s, x.Cond)
				c.operands(ds)
			}
		case *ast.Parameter:
			// A default converts to the parameter's declared type (LRM 6.20.2).
			if x.DefaultExpr != nil && x.Name != "" && !x.IsSpecparam && x.Type.Name != "type" && x.Type.Name != "" {
				name := &ast.Ident{Name: x.Name}
				name.SetPos(x.Pos())
				c.assign(s, name, x.DefaultExpr)
			}
		case *ast.Variable:
			c.noteType(s, x)
			// An initializer is an assignment to the variable (LRM 6.8).
			if x.InitialExpr != nil && x.Name != "" {
				name := &ast.Ident{Name: x.Name}
				name.SetPos(x.Pos())
				c.assign(s, name, x.InitialExpr)
			}
		case *ast.ContinuousAssign:
			for i := range x.Assigns {
				c.selects(s, x.Assigns[i].LHS)
				c.selects(s, x.Assigns[i].RHS)
				c.assign(s, x.Assigns[i].LHS, x.Assigns[i].RHS)
				c.comparisons(s, x.Assigns[i].RHS)
			}
			return false
		case *ast.Assign:
			c.selects(s, x.LHS)
			c.selects(s, x.RHS)
			if x.Op == "=" || x.Op == "<=" {
				c.assign(s, x.LHS, x.RHS)
			}
			c.comparisons(s, x.RHS)
			return false
		case *ast.Binary:
			c.comparison(s, x)
		case *ast.MemberSelect:
			c.selects(s, x)
			return false
		case *ast.RangeSelect:
			c.selects(s, x)
			return false
		case *ast.Call:
			if x.With != nil {
				return false // its iterator is not a name outside it
			}
		}
		return true
	})
}

// comparisons checks every comparison within e.
func (c *assignChecker) comparisons(s *sema.Scope, e ast.Expr) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.Binary:
			c.comparison(s, x)
		case *ast.Call:
			return x.With == nil // as above
		}
		return true
	})
}

// comparison reports an equality between aggregates of types that are not
// equivalent (LRM 11.2.2). Like an assignment's, their sizes depend on
// parameters, so it is decided per elaborated node.
func (c *assignChecker) comparison(s *sema.Scope, e *ast.Binary) {
	switch e.Op {
	case "==", "!=", "===", "!==":
	default:
		return
	}
	be, _ := c.inst.Bind(s, e)
	if sema.BadComparison(be) {
		b := be.(*sema.BBinary)
		c.e.errorf(diag.CodeIncompatibleTypes, e.Pos(), "cannot compare %s with %s", b.X.Type(), b.Y.Type())
	}
}

func (c *assignChecker) assign(s *sema.Scope, lhs, rhs ast.Expr) {
	if lhs == nil || rhs == nil {
		return
	}
	switch unparen(lhs).(type) {
	case *ast.Concat, *ast.AssignPattern, *ast.Streaming:
		return
	}
	// A string literal fills an array of bytes (LRM 5.9).
	if lit, ok := unparen(rhs).(*ast.Literal); ok && lit.Kind == ast.LitString {
		if l, ds := c.inst.Bind(s, lhs); len(ds) == 0 {
			switch sema.Resolve(l.Type()).(type) {
			case *sema.UnpackedArray, *sema.DynamicArray, *sema.Queue:
				return
			}
		}
	}
	l, ds := c.inst.Bind(s, lhs)
	if tg, ok := unparen(rhs).(*ast.Tagged); ok && len(ds) == 0 {
		if u, ok := sema.Resolve(l.Type()).(*sema.Union); ok && u.Tagged {
			i := slices.IndexFunc(u.Members, func(m sema.Member) bool { return m.Name == tg.Member })
			switch {
			case i < 0:
				c.e.errorf(diag.CodeUndeclared, tg.Pos(), "%s has no member %q", u, tg.Member)
			case u.Members[i].Type == sema.Void && tg.X != nil:
				c.e.errorf(diag.CodeIncompatibleTypes, tg.Pos(), "member %q of %s is void and takes no value", tg.Member, u)
			case u.Members[i].Type != sema.Void && tg.X == nil:
				c.e.errorf(diag.CodeIncompatibleTypes, tg.Pos(), "member %q of %s needs a value", tg.Member, u)
			}
		}
	}
	// A typedef whose type could not be worked out is no surer than no type.
	if len(ds) != 0 || sema.IsInvalid(sema.Resolve(l.Type())) || !typedByItself(rhs, l.Type()) {
		return
	}
	r, ds := c.inst.Bind(s, rhs)
	c.operands(ds)
	if len(ds) != 0 {
		return
	}
	if _, isInst := c.instanceNode(s, rhs); isInst {
		// An interface instance has no type of its own here.
		c.virtualInterfaceParams(s, rhs, l.Type(), nil)
		return
	}
	if sema.IsInvalid(sema.Resolve(r.Type())) {
		return
	}
	switch sema.AssignmentOf(l.Type(), rhs, r.Type()) {
	case sema.Incompatible:
		if c.inst.OpenBase(r.Type()) {
			return // it may derive from the target by way of what is missing
		}
		c.e.errorf(diag.CodeIncompatibleTypes, rhs.Pos(), "cannot assign %s to %s", r.Type(), l.Type())
	case sema.CastRequired:
		c.e.errorf(diag.CodeCastRequired, rhs.Pos(), "assigning %s to %s needs a cast", r.Type(), l.Type())
	default:
		c.virtualInterfaceParams(s, rhs, l.Type(), r.Type())
	}
}

// typedByItself reports whether the type of e does not depend on the target of
// the assignment it is the right side of.
func typedByItself(e ast.Expr, target sema.Type) bool {
	switch x := unparen(e).(type) {
	case *ast.AssignPattern, *ast.Tagged, *ast.New, *ast.Streaming:
		return false
	case *ast.Concat, *ast.Replicate:
		return sema.IsIntegral(target)
	case *ast.Conditional:
		return typedByItself(x.Then, target) && typedByItself(x.Else, target)
	}
	return true
}

// selects checks the member and part selects within e, per node: both depend on
// types that parameters may change.
func (c *assignChecker) selects(s *sema.Scope, e ast.Expr) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.MemberSelect:
			c.member(s, x)
		case *ast.RangeSelect:
			if x.Kind == ast.RangeColon {
				c.direction(s, x)
			}
		case *ast.Call:
			return x.With == nil // its iterator is not a name outside it
		}
		return true
	})
}

// member reports a member selected from a value whose type has none of that
// name (LRM 6.16, 6.19.5, 7.2, 7.5, 7.9, 7.10, 7.12).
func (c *assignChecker) member(s *sema.Scope, e *ast.MemberSelect) {
	if c.hierarchical(s, e) {
		return
	}
	x, ds := c.inst.Bind(s, e.X)
	if len(ds) != 0 || e.Member == "" {
		return
	}
	if _, isType := x.(*sema.BTypeRef); isType {
		return
	}
	if t := sema.Resolve(x.Type()); !hasMember(t, e.Member) {
		c.e.errorf(diag.CodeUndeclared, e.Pos(), "%s has no member %q", t, e.Member)
	}
}

// direction reports a part-select whose bounds run the other way to the range
// it selects from (LRM 11.5.1).
func (c *assignChecker) direction(s *sema.Scope, e *ast.RangeSelect) {
	x, ds := c.inst.Bind(s, e.X)
	if len(ds) != 0 {
		return
	}
	var of sema.Range
	switch t := sema.Resolve(x.Type()).(type) {
	case *sema.Integral:
		if !t.HasRange {
			return
		}
		of = t.Range
	case *sema.PackedArray:
		of = t.Range
	default:
		return // a queue's slice that runs backwards is empty
	}
	bound := func(b ast.Expr) (int64, bool) {
		v, ds := c.inst.Eval(s, b)
		if len(ds) != 0 || v.Kind != sema.ConstInt || !v.Int.IsKnown() {
			return 0, false
		}
		return v.Int64()
	}
	l, lok := bound(e.Left)
	r, rok := bound(e.Right)
	if lok && rok && l != r && of.Left != of.Right && (l > r) != (of.Left > of.Right) {
		c.e.errorf(diag.CodeInvalidExpression, e.Pos(), "part-select [%d:%d] runs the other way to [%d:%d] (LRM 11.5.1)", l, r, of.Left, of.Right)
	}
}

// hasMember reports whether a value of type t may have a member or method
// called name. It says yes of any type whose members are not known here, and
// of rand_mode, which every random variable of a class has, whatever its type
// (LRM 18.8).
func hasMember(t sema.Type, name string) bool {
	if name == "rand_mode" {
		return true
	}
	switch t := t.(type) {
	case *sema.Integral, *sema.Real:
		return false
	case *sema.Enum:
		return enumMethods[name]
	case *sema.Struct:
		return slices.ContainsFunc(t.Members, func(m sema.Member) bool { return m.Name == name })
	case *sema.Union:
		return slices.ContainsFunc(t.Members, func(m sema.Member) bool { return m.Name == name })
	case *sema.UnpackedArray:
		return arrayMethods[name] || name == "size"
	case *sema.DynamicArray:
		return arrayMethods[name] || name == "size" || name == "delete"
	case *sema.Queue:
		return arrayMethods[name] || queueMethods[name]
	case *sema.AssocArray:
		return arrayMethods[name] || assocMethods[name]
	}
	if t == sema.String {
		return stringMethods[name]
	}
	return true
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	enumMethods   = words("first last next prev num name")
	stringMethods = words("len putc getc toupper tolower compare icompare substr atoi atohex atooct atobin atoreal itoa hextoa octtoa bintoa realtoa")
	arrayMethods  = words("find find_index find_first find_first_index find_last find_last_index min max unique unique_index reverse sort rsort shuffle sum product and or xor map")
	queueMethods  = words("size insert delete pop_front pop_back push_front push_back")
	assocMethods  = words("num size delete exists first last next prev")
)

// operands reports the operands that an operator cannot take together, from
// what binding an expression found. Its other diagnostics have checks of their
// own, or are not sure enough to report from here.
func (c *assignChecker) operands(ds []diag.Diagnostic) {
	for _, d := range ds {
		if d.Code == diag.CodeIncompatibleTypes {
			c.e.emit(d)
		}
	}
}

// hierarchical reports a hierarchical name that reaches a place of the design
// and then names something it does not have (LRM 23.6), and says whether e is
// a hierarchical name at all.
func (c *assignChecker) hierarchical(s *sema.Scope, e *ast.MemberSelect) bool {
	var path []string
	var walk func(x ast.Expr) bool
	walk = func(x ast.Expr) bool {
		switch x := x.(type) {
		case *ast.Ident:
			path = append(path, x.Name)
			return true
		case *ast.MemberSelect:
			if !walk(x.X) {
				return false
			}
			path = append(path, x.Member)
			return true
		}
		return false
	}
	if !walk(e) || len(path) < 2 {
		return false
	}
	if sym := s.Lookup(path[0]).Symbol; sym != nil && sema.IsValueSymbol(sym) {
		return false // a member of a variable
	}
	if c.inst.MissingName(path) {
		c.e.errorf(diag.CodeUndeclared, e.Pos(), "could not resolve the hierarchical name %s", strings.Join(path, "."))
	}
	return true
}
