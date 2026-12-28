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
// So it is judged for each of them, whatever the enum is written in, a default
// that an override replaces included, and whether or not CheckAssignments is
// set.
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
	spec  *ast.Class // whose body is walked, if any
	found bodyFindings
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
		key := keyer.Key(n)
		if key != "" && seen[key] {
			return true
		}
		inst := c.e.model.NewInstance(c.e.nodeEnv(n))
		for _, en := range enums {
			c.found.add(0, inst.CheckDeclaration(en.Scope, en.Enum))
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
	c.checkedNodes(d)
	c.ignoredElements()
	c.outsideDesign()
	c.e.eachSpecialization(&c.specs, &c.found, func(spec *classSpec, ds *[]diag.Diagnostic) *sema.Instance {
		inst := c.e.model.NewInstance(spec.env)
		c.spec = spec.decl
		for _, en := range c.enums[spec.decl] {
			*ds = append(*ds, inst.CheckDeclaration(en.Scope, en.Enum)...)
		}
		if c.names[ident.Canon(spec.decl.Name)] {
			_, types, _ := spec.typ.Specialization()
			for _, p := range spec.scope.Symbols() {
				if t, ok := types[p]; ok {
					c.note(inst, t)
				}
			}
			for i := range spec.decl.Params {
				c.walk(inst, spec.scope, &spec.decl.Params[i])
			}
			for i := range spec.decl.ExtendsTypes {
				c.walk(inst, spec.scope, &spec.decl.ExtendsTypes[i])
			}
			for _, item := range spec.decl.Body {
				c.walk(inst, spec.scope, item)
			}
			for _, item := range c.e.model.OutOfBlockBodies(spec.scope) {
				c.walk(inst, spec.scope, item)
			}
		}
		return inst
	})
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
		note := func(n ast.Node) bool {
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
		}
		ast.Inspect(decl, note)
		for _, d := range c.e.model.OutOfBlockBodies(cs) {
			ast.Inspect(d, note)
		}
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
				c.walk(inst, n.Scope, &cont.Params[i]) // one overridden too
			}
			for i := range cont.Ports {
				c.walk(inst, n.Scope, &cont.Ports[i])
			}
		}
		for _, decl := range n.Body() {
			c.walk(inst, n.Scope, decl)
		}
		return true
	})
}

// ignoredElements notes what the nested elements that have no instance name
// whatever their parameters are.
func (c *enumCheck) ignoredElements() {
	c.e.checkIgnored(func(x ignored, inst *sema.Instance, open bool) []diag.Diagnostic {
		if open {
			for _, item := range x.items() {
				c.walk(inst, x.scope, item)
			}
		}
		return nil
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
	if !c.specs.full() {
		c.e.noteSpecialization(&c.specs, inst, t)
	}
}

// walk notes the specializations named under root, which is in scope s. What a
// generate construct holds is elaborated as a node of its own, and the body of
// a class with parameters is walked for each specialization.
func (c *enumCheck) walk(inst *sema.Instance, s *sema.Scope, root ast.Node) {
	s, skip := c.e.home(s, root, c.spec, nil)
	if skip {
		return
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if n != nil && n != root {
			if in, skip := c.e.home(s, n, c.spec, nil); skip {
				return false
			} else if in != s {
				c.walk(inst, in, n)
				return false
			}
		}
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
