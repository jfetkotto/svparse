package elab

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// An enum whose base type or member values rest on parameters or genvars has
// those that each instance, generate block or class specialization gives it, and
// what one gives may break a rule that another keeps (LRM 6.19, 8.25, 23.10).
// So it is judged for each of them, by one rule (judge), whatever the enum is
// written in and whether or not CheckAssignments is set.
//
// The instances are the nodes of the design. The specializations are all that
// it names, however it names them: as a type, or only as the prefix of a
// member, "C #(1)::e v;" and "i = C #(1)::B;". That is more than those whose
// bodies checkSpecializations checks. Few designs have such an enum in a class,
// and only the names that can lead to one are followed, so the others pay for
// next to nothing.

// enumCheck is what checkEnums looks for.
type enumCheck struct {
	e *elaborator
	// enums is the enums to judge in classes, by the class they are in.
	enums map[*ast.Class][]sema.EnumDecl
	// names is the names of the classes with such an enum, and of those with
	// parameters whose bodies name one of them, and so on.
	names map[string]bool
	specs specs
	found bodyFindings
	// members is the names of the members of the enums that are in the default
	// of a class parameter. named holds the types before a "::" and one of them,
	// by enum, and unused what is wrong with an enum in a specialization that
	// overrides the parameter and does not name a member itself.
	members map[string][]*ast.Enum
	named   map[*ast.Enum][]sema.Type
	unused  []unusedEnum
}

type unusedEnum struct {
	spec  classSpec
	enum  *ast.Enum
	diags []diag.Diagnostic
}

// checkEnums checks the enums of every instance of the design, and of every
// specialization that the design names in what is elaborated. A class body
// counts for the specializations found of it, not as it is declared. A line
// that is wrong for several is reported once.
func (e *elaborator) checkEnums(d *Design) {
	c := &enumCheck{e: e, enums: e.model.SpecializedEnums()}
	c.nodes(d)
	if len(c.enums) > 0 {
		c.classes(d)
	}
	c.found.emit(e)
}

// judge is what is wrong with the enum en, of the element or class with scope
// s, for inst. An enum in the default of a parameter is judged where the
// default is in use: where overrides says the parameter has it, or a member of
// the enum is named (see sema.OpenEnums). unused is set if it is not.
func (c *enumCheck) judge(inst *sema.Instance, s *sema.Scope, en sema.EnumDecl, overrides func(*sema.Symbol) bool) (ds []diag.Diagnostic, unused bool) {
	ds = inst.CheckDeclaration(en.Scope, en.Enum)
	if len(ds) == 0 {
		return nil, false
	}
	p := s.DefaultWith(en.Enum)
	return ds, p != nil && overrides(p) && !c.e.model.NamesMember(s, p, en.Enum)
}

// nodes judges the enums of the instances and generate blocks of the design,
// once for those that give them the same values.
func (c *enumCheck) nodes(d *Design) {
	open := map[*sema.Scope][]sema.EnumDecl{}
	seen := map[string]bool{}
	var keyer Keyer
	d.Walk(func(n *Node) bool {
		if c.e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		enums, ok := open[n.Scope]
		if !ok {
			enums = c.e.model.OpenEnums(n.Scope)
			open[n.Scope] = enums
		}
		if len(enums) == 0 {
			return true
		}
		// Two instances with the same values may differ in whether a default
		// gave them, which the key does not say.
		key := keyer.Key(n)
		if key != "" {
			for i := range n.Params {
				if n.Params[i].Overridden {
					key += "\x00" + n.Params[i].Name
				}
			}
			if seen[key] {
				return true
			}
		}
		inst := c.e.model.NewInstance(c.e.nodeEnv(n))
		for _, en := range enums {
			ds, unused := c.judge(inst, n.Scope, en, func(sym *sema.Symbol) bool {
				for i := range n.Params {
					if n.Params[i].Sym == sym {
						return n.Params[i].Overridden
					}
				}
				return false
			})
			if !unused {
				c.found.add(0, ds)
			}
		}
		if key != "" && !inst.UsedHierarchy() {
			seen[key] = true // otherwise it depends on where the instance is
		}
		return true
	})
}

// classes judges the enums of the specializations.
func (c *enumCheck) classes(d *Design) {
	c.findNames()
	c.findMembers()
	c.specs.byOverrides = true
	c.checkedNodes(d)
	c.outsideDesign()
	c.e.eachSpecialization(&c.specs, &c.found, func(spec *classSpec, ds *[]diag.Diagnostic) *sema.Instance {
		inst := c.e.model.NewInstance(spec.env)
		for _, en := range c.enums[spec.decl] {
			found, unused := c.judge(inst, spec.scope, en, spec.typ.Overrides)
			if unused {
				c.unused = append(c.unused, unusedEnum{*spec, en.Enum, found})
				continue
			}
			*ds = append(*ds, found...)
		}
		if c.names[ident.Canon(spec.decl.Name)] {
			// A default is what the values say, if it was used.
			_, types, _ := spec.typ.Specialization()
			for _, p := range spec.scope.Symbols() {
				if t, ok := types[p]; ok {
					c.note(inst, t)
				}
			}
			for i := range spec.decl.ExtendsTypes {
				c.walk(inst, spec.scope, &spec.decl.ExtendsTypes[i])
			}
			for _, item := range spec.decl.Body {
				c.walk(inst, spec.scope, item)
			}
		}
		return inst
	})
	// "C #(1, int)::A" names a member from outside the class.
	for i := range c.unused {
		u := &c.unused[i]
		for _, t := range c.named[u.enum] {
			if sema.Identical(t, u.spec.typ) {
				c.found.add(u.spec.gen, u.diags)
				break
			}
		}
	}
}

// findMembers works out members.
func (c *enumCheck) findMembers() {
	c.members, c.named = map[string][]*ast.Enum{}, map[*ast.Enum][]sema.Type{}
	for decl, enums := range c.enums {
		cs, ok := c.e.model.ScopeOf(decl)
		if !ok {
			continue
		}
		for _, en := range enums {
			if cs.DefaultWith(en.Enum) == nil {
				continue
			}
			for i := range en.Enum.Members {
				for _, name := range en.Enum.Members[i].Names() {
					c.members[ident.Canon(name)] = append(c.members[ident.Canon(name)], en.Enum)
				}
			}
		}
	}
}

// member notes the type before the "::" of x, if a member of an enum of members
// may be what follows it.
func (c *enumCheck) member(inst *sema.Instance, s *sema.Scope, x *ast.ScopedName) {
	enums := c.members[ident.Canon(x.Name)]
	if len(enums) == 0 {
		return
	}
	if t, ds := inst.ResolveTypeExpr(s, x.Scope); len(ds) == 0 {
		for _, en := range enums {
			c.named[en] = append(c.named[en], t)
		}
	}
}

// findNames works out names.
func (c *enumCheck) findNames() {
	c.names = map[string]bool{}
	for decl := range c.enums {
		c.names[ident.Canon(decl.Name)] = true
	}
	mentions := map[string]map[string]bool{} // by class, the names in its body
	for _, cs := range c.e.model.ParameterizedClasses() {
		decl := cs.Node.(*ast.Class)
		in := mentions[ident.Canon(decl.Name)]
		if in == nil {
			in = map[string]bool{}
			mentions[ident.Canon(decl.Name)] = in
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Class:
				return n == decl || len(n.Params) == 0
			case *ast.Type:
				in[ident.Canon(n.Name)] = true
				if n.PackageQualifier != "" {
					for _, s := range strings.Split(n.PackageQualifier, "::") {
						in[ident.Canon(s)] = true
					}
				}
			case *ast.ParameterizedName:
				in[ident.Canon(n.Name)] = true
			case *ast.ScopedName:
				in[ident.Canon(n.Name)] = true
			case *ast.Ident:
				in[ident.Canon(n.Name)] = true
			}
			return true
		})
	}
	for more := true; more; {
		more = false
		for name, in := range mentions {
			if c.names[name] {
				continue
			}
			for m := range in {
				if c.names[m] {
					c.names[name], more = true, true
					break
				}
			}
		}
	}
}

// checkedNodes notes what the instances and blocks of the design name, once
// for those with the same specialization key.
func (c *enumCheck) checkedNodes(d *Design) {
	seen := map[string]bool{}
	var keyer Keyer
	d.Walk(func(n *Node) bool {
		if c.e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		if key := keyer.Key(n); key != "" {
			if seen[key] {
				return true
			}
			seen[key] = true
		}
		inst := c.e.model.NewInstance(c.e.nodeEnv(n))
		for i := range n.Params {
			p := &n.Params[i]
			if p.IsType {
				c.note(inst, p.TypeValue)
			}
		}
		if cont, ok := nodeContainer(n); ok {
			for i := range cont.Params {
				p := &cont.Params[i]
				if q, ok := n.Param(p.Name); ok && !q.IsType && !q.Overridden {
					c.walk(inst, n.Scope, p)
				}
			}
			for i := range cont.Ports {
				c.walk(inst, n.Scope, &cont.Ports[i])
			}
		}
		for _, decl := range nodeBody(n) {
			c.walk(inst, n.Scope, decl)
		}
		return true
	})
}

// outsideDesign notes what packages and the compilation unit name (see
// checkOutsideDesign).
func (c *enumCheck) outsideDesign() {
	inst := c.e.model.NewInstance(c.e.newEnv(nil, nil, nil))
	for _, f := range c.e.comp.Files() {
		us, _ := c.e.model.UnitScope(f.Path)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.Package:
				if ps, ok := c.e.model.ScopeOf(d); ok {
					for _, item := range d.Body {
						c.walk(inst, ps, item)
					}
				}
			case *ast.Container, *ast.UDP, *ast.ExternContainer, *ast.Config, *ast.Bind:
			default:
				if us != nil {
					c.walk(inst, us, decl)
				}
			}
		}
	}
}

// note adds the specialization t.
func (c *enumCheck) note(inst *sema.Instance, t sema.Type) {
	if len(c.specs.list) < maxSpecializations {
		c.e.noteSpecialization(&c.specs, inst, t)
	}
}

// walk notes the specializations named under root, which is in scope s. What a
// generate construct holds is elaborated as a node of its own, and the body of
// a class with parameters is walked for each specialization.
func (c *enumCheck) walk(inst *sema.Instance, s *sema.Scope, root ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case nil:
			return false
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
			c.header(inst, s, x)
			return false
		case *ast.Class:
			if len(x.Params) > 0 {
				return false
			}
		}
		if inner, ok := c.e.model.ScopeOf(n); ok && inner != s {
			ast.Inspect(n, func(x ast.Node) bool {
				if x == n {
					return true
				}
				if x != nil {
					c.walk(inst, inner, x)
				}
				return false
			})
			return false
		}
		switch x := n.(type) {
		case *ast.Type:
			c.typeNames(inst, s, x)
		case *ast.ParameterizedName:
			if c.names[ident.Canon(x.Name)] {
				c.resolve(inst, s, x)
			}
		case *ast.ScopedName:
			c.member(inst, s, x)
		case *ast.ParamOverride:
			c.bareName(inst, s, x.ValueExpr)
		case *ast.Parameter:
			if x.Type.Name == "type" {
				c.bareName(inst, s, x.DefaultExpr)
			}
		}
		return true
	})
}

// header notes what the conditions of the generate construct x name, up to the
// one that decides it (LRM 27.4, 27.5).
func (c *enumCheck) header(inst *sema.Instance, s *sema.Scope, x ast.Node) {
	expr := func(s *sema.Scope, e ast.Expr) {
		if e != nil {
			c.walk(inst, s, e)
		}
	}
	switch x := x.(type) {
	case *ast.GenerateIf:
		for ok := true; ok; {
			expr(s, x.Cond)
			v, ds := inst.Eval(s, x.Cond)
			if n, ok := v.Int64(); len(ds) > 0 || !ok || n != 0 {
				return
			}
			x, ok = x.Else.(*ast.GenerateIf)
		}
	case *ast.GenerateFor:
		s = c.e.model.HeaderScope(s, x)
		expr(s, x.Init)
		expr(s, x.Cond)
	case *ast.GenerateCase:
		expr(s, x.Expr)
		for i := range x.Items {
			for _, e := range x.Items[i].Exprs {
				expr(s, e)
			}
		}
	}
}

// bareName notes the class that e, given to a type parameter, is only the name
// of: its default specialization (LRM 8.25).
func (c *enumCheck) bareName(inst *sema.Instance, s *sema.Scope, e ast.Expr) {
	switch x := e.(type) {
	case *ast.Ident:
		if !c.names[ident.Canon(x.Name)] {
			return
		}
	case *ast.ScopedName:
		if !c.names[ident.Canon(x.Name)] {
			return
		}
	default:
		return
	}
	if s.ClassifyName(e) == sema.NameType {
		c.resolve(inst, s, e)
	}
}

// typeNames notes the class t names, and those written with a parameter list
// before a "::" in it.
func (c *enumCheck) typeNames(inst *sema.Instance, s *sema.Scope, t *ast.Type) {
	if t.Name == "" || t.PackageQualifier == "" && !t.Plain && ident.Keyword(t.Name) {
		return
	}
	if c.names[ident.Canon(t.Name)] {
		te := &ast.TypeExpr{Type: *t}
		te.SetPos(t.Position)
		c.resolve(inst, s, te)
	}
	if t.PackageQualifier == "" {
		return
	}
	var scope ast.Expr
	for i, name := range strings.Split(t.PackageQualifier, "::") {
		var ovs []ast.ParamOverride
		switch {
		case i == t.QualifierSegment:
			ovs = t.QualifierOverrides
		case i < len(t.ScopeOverrides):
			ovs = t.ScopeOverrides[i]
		}
		switch {
		case ovs != nil:
			pn := &ast.ParameterizedName{Scope: scope, Name: name, Overrides: ovs}
			pn.SetPos(t.Position)
			scope = pn
			if c.names[ident.Canon(name)] {
				c.resolve(inst, s, pn)
			}
		case scope == nil:
			id := &ast.Ident{Name: name}
			id.SetPos(t.Position)
			scope = id
		default:
			sn := &ast.ScopedName{Scope: scope, Name: name}
			sn.SetPos(t.Position)
			scope = sn
		}
	}
}

// resolve notes the class e names, if it is one: what is wrong with e is
// reported where it is written.
func (c *enumCheck) resolve(inst *sema.Instance, s *sema.Scope, e ast.Expr) {
	if t, ds := inst.ResolveTypeExpr(s, e); len(ds) == 0 {
		c.note(inst, t)
	}
}
