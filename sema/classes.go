package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// builtinMethods are the methods every class has and none may redefine
// (LRM 18.6.3, 18.8, 18.9).
var builtinMethods = map[string]bool{"randomize": true, "rand_mode": true, "constraint_mode": true}

// qualKey is the key of the out-of-block declaration of name in the class
// scope: both canonical, so "\C::f" and "C::\f" are one (LRM 5.6.1).
func qualKey(scope, name string) string { return canonName(scope) + "::" + canonName(name) }

// externalDefinitions returns the out-of-block definitions of the compilation,
// "Class::name" for each "function C::f", "task C::t" and "constraint C::c"
// that has a body (LRM 8.24, 18.5.1).
func (c *checker) externalDefinitions() map[string]bool {
	if c.external != nil {
		return c.external
	}
	c.external = map[string]bool{}
	for _, f := range c.m.comp.files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch d := n.(type) {
			case *ast.Function:
				if d.Scope != "" && !d.Prototype {
					c.external[qualKey(d.Scope, d.Name)] = true
				}
			case *ast.Task:
				if d.Scope != "" && !d.Prototype {
					c.external[qualKey(d.Scope, d.Name)] = true
				}
			case *ast.Constraint:
				if d.Scope != "" && !d.Prototype {
					c.external[qualKey(d.Scope, d.Name)] = true
				}
			}
			return true
		})
	}
	return c.external
}

// classRules checks one class declaration (scope cs) against the rules of LRM
// chapters 8 and 18 that need no expression typing: abstract members belong to
// virtual classes only, a concrete class implements every abstract member it
// inherits, an extern constraint has a definition, and the built-in
// randomization methods stay as they are.
func (c *checker) classRules(cs *Scope, cl *ast.Class) {
	abstract := cl.Virtual || cl.IsInterfaceClass
	for _, d := range cl.Body {
		switch n := d.(type) {
		case *ast.Function:
			c.memberRules(cl, abstract, n.Name, n.Scope, n.Pure, n.Pos())
			c.externBody(cl, n.Name, n.Scope, n.Prototype, n.Pure, n.Pos())
			c.overrides(cs, cl, n.Name, n.Scope, n.ReturnType, n.Args, n.Pos())
		case *ast.Task:
			c.memberRules(cl, abstract, n.Name, n.Scope, n.Pure, n.Pos())
			c.externBody(cl, n.Name, n.Scope, n.Prototype, n.Pure, n.Pos())
			c.overrides(cs, cl, n.Name, n.Scope, ast.Type{}, n.Args, n.Pos())
		case *ast.Constraint:
			if n.Pure && !abstract {
				c.errorf(diag.CodeClassRule, "18.5.2", n.Pos(), "pure constraint %q is in class %q, which is not virtual", n.Name, cl.Name)
			}
			if n.Extern && n.Scope == "" && !c.externalDefinitions()[qualKey(cl.Name, n.Name)] {
				c.errorf(diag.CodeClassRule, "18.5.1", n.Pos(), "constraint %q of class %q is declared extern but never defined", n.Name, cl.Name)
			}
		}
	}
	if !abstract && cs != nil {
		c.unimplemented(cs, cl)
	}
	c.extendsRules(cs, cl)
	c.interfaceTargets(cs, cl)
	c.randcRules(cl)
	c.randRules(cs, cl)
	c.interfaceRules(cs, cl)
	c.implementsAll(cs, cl)
	c.memberTypes(cs, cl)
}

// randcRules reports the uses of a randc variable that the constraint
// language does not allow: ordering it in "solve ... before", giving it a soft
// constraint or a distribution (LRM 18.5.4, 18.5.10, 18.5.14).
func (c *checker) randcRules(cl *ast.Class) {
	randc := map[string]bool{}
	for _, d := range cl.Body {
		if v, ok := d.(*ast.Variable); ok && v.IsRandC {
			randc[canonName(v.Name)] = true
		}
	}
	if len(randc) == 0 {
		return
	}
	uses := func(e ast.Expr) string {
		found := ""
		ast.Inspect(e, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && randc[canonName(id.Name)] && found == "" {
				found = id.Name
			}
			return found == ""
		})
		return found
	}
	for _, d := range cl.Body {
		con, ok := d.(*ast.Constraint)
		if !ok {
			continue
		}
		for _, it := range con.Items {
			ast.Inspect(it, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ConstraintExpr:
					if n.Soft {
						if v := uses(n.X); v != "" {
							c.errorf(diag.CodeClassRule, "18.5.13", n.Pos(), "soft constraint on randc variable %q", v)
						}
					}
				case *ast.Dist:
					if v := uses(n.X); v != "" {
						c.errorf(diag.CodeClassRule, "18.5.4", n.Pos(), "distribution on randc variable %q", v)
					}
				case *ast.ConstraintSolve:
					for _, list := range [][]ast.Expr{n.Solve, n.Before} {
						for _, e := range list {
							if v := uses(e); v != "" {
								c.errorf(diag.CodeClassRule, "18.5.9", e.Pos(), "randc variable %q cannot be ordered with solve ... before", v)
							}
						}
					}
				}
				return true
			})
		}
	}
}

func (c *checker) memberRules(cl *ast.Class, abstract bool, name, scope string, pure bool, at ast.Position) {
	if scope != "" {
		return
	}
	if builtinMethods[name] {
		c.errorf(diag.CodeClassRule, "18.6.3", at, "%q is a built-in method of every class and cannot be redefined", name)
	}
	if pure && !abstract {
		c.errorf(diag.CodeClassRule, "8.21", at, "pure virtual method %q is in class %q, which is not virtual", name, cl.Name)
	}
}

// unimplemented reports a concrete class that inherits an abstract method or
// constraint it does not define, directly or in a class between it and the one
// declaring it (LRM 8.21, 18.5.2).
func (c *checker) unimplemented(cs *Scope, cl *ast.Class) {
	defined := map[string]bool{}
	define := func(k *ast.Class) {
		for _, d := range k.Body {
			switch n := d.(type) {
			case *ast.Function:
				if !n.Pure && !n.Prototype || n.Prototype && !n.Pure && c.externalDefinitions()[qualKey(k.Name, n.Name)] {
					defined[canonName(n.Name)] = true
				}
			case *ast.Task:
				if !n.Pure && !n.Prototype || n.Prototype && !n.Pure && c.externalDefinitions()[qualKey(k.Name, n.Name)] {
					defined[canonName(n.Name)] = true
				}
			case *ast.Constraint:
				if !n.Pure && (!n.Prototype || c.externalDefinitions()[qualKey(k.Name, n.Name)]) {
					defined["constraint "+canonName(n.Name)] = true
				}
			}
		}
	}
	define(cl)
	sc := cs
	for i := 0; i < baseChainLimit; i++ {
		sc = c.m.superScope(sc)
		if sc == nil {
			return
		}
		base, ok := sc.Node.(*ast.Class)
		if !ok {
			return
		}
		for _, d := range base.Body {
			var key, what string
			switch n := d.(type) {
			case *ast.Function:
				if n.Pure {
					key, what = canonName(n.Name), "method"
				}
			case *ast.Task:
				if n.Pure {
					key, what = canonName(n.Name), "method"
				}
			case *ast.Constraint:
				if n.Pure {
					key, what = "constraint "+canonName(n.Name), "constraint"
				}
			}
			if key != "" && !defined[key] {
				name := ""
				switch n := d.(type) {
				case *ast.Function:
					name = n.Name
				case *ast.Task:
					name = n.Name
				case *ast.Constraint:
					name = n.Name
				}
				c.errorf(diag.CodeClassRule, "8.21", cl.Pos(), "class %q is not virtual but does not implement the pure %s %q of %q", cl.Name, what, name, base.Name)
				defined[key] = true // once per member
			}
		}
		define(base)
	}
}

// checkNew reports "new" on a handle whose class cannot be constructed: a
// virtual (abstract) class or an interface class (LRM 8.21, 8.26.5).
func (c *checker) checkNew(s *Scope, t Type, e ast.Expr) {
	if na, ok := unparen(e).(*ast.NewArray); ok {
		// "new[n]" gives a dynamic array a size (LRM 7.5.1).
		switch Resolve(t).(type) {
		case *UnpackedArray, *Queue, *AssocArray, *Integral, *PackedArray, *Enum, *Struct:
			c.errorf(diag.CodeClassRule, "7.5.1", na.Pos(), "\"new[]\" sizes a dynamic array, but the target is a %s", t)
		}
		return
	}
	n, ok := unparen(e).(*ast.New)
	if !ok || s == nil {
		return
	}
	if cl, isClass := Resolve(t).(*Class); isClass && cl.Name == "process" && builtinClasses["process"] == cl {
		c.errorf(diag.CodeClassRule, "9.7", n.Pos(), "a process object is made by running a process, not with new")
		return
	}
	if n.Copy != nil {
		// "new x" copies a handle of a class the target can hold (LRM 8.12).
		if x, _ := c.m.Query(s, n.Copy); x != nil {
			if _, isClass := Resolve(x.Type()).(*Class); isClass && Assignment(t, x.Type()) == Incompatible {
				c.errorf(diag.CodeClassRule, "8.12", n.Pos(), "cannot copy a %s into a %s", x.Type(), t)
			}
		}
		return
	}
	if n.Scope != nil {
		// "B::new" builds a B, which the target must be able to hold (LRM 8.8).
		if id, ok := n.Scope.(*ast.Ident); ok {
			ct, _ := c.m.ResolveType(s, &ast.Type{Position: id.Pos(), Name: id.Name})
			if _, isClass := Resolve(ct).(*Class); isClass && Assignment(t, ct) == Incompatible {
				c.errorf(diag.CodeClassRule, "8.8", n.Pos(), "%s::new makes a %s, which cannot be assigned to a %s", id.Name, ct, t)
			}
		}
		return
	}
	cls, ok := Resolve(t).(*Class)
	if !ok {
		switch Resolve(t).(type) {
		case *Integral, *Enum, *Struct, *Real:
			c.errorf(diag.CodeClassRule, "8.4", n.Pos(), "\"new\" makes an object of a class, but the target is a %s", t)
		}
		return
	}
	sym := s.Lookup(cls.Name).Symbol
	if sym == nil {
		return
	}
	if decl, ok := sym.Decl.(*ast.Class); ok {
		switch {
		case decl.IsInterfaceClass:
			c.errorf(diag.CodeClassRule, "8.26.5", n.Pos(), "interface class %q cannot be constructed", cls.Name)
		case decl.Virtual:
			c.errorf(diag.CodeClassRule, "8.21", n.Pos(), "virtual class %q is abstract and cannot be constructed", cls.Name)
		default:
			c.constructorArgs(decl, n)
		}
	}
}

// constructorArgs reports "new" given fewer arguments than the constructor
// of its class takes without a default (LRM 8.7).
func (c *checker) constructorArgs(decl *ast.Class, n *ast.New) {
	for _, d := range decl.Body {
		f, ok := d.(*ast.Function)
		if !ok || f.Name != "new" || f.Scope != "" || f.DefaultArgs {
			continue
		}
		need := 0
		for _, a := range inheritedArgs(f.Args) {
			if a.DefaultExpr == nil {
				need++
			}
		}
		if len(n.Args) < need {
			c.errorf(diag.CodeArgumentCount, "8.7", n.Pos(), "the constructor of class %q needs %d argument(s), not %d", decl.Name, need, len(n.Args))
		}
		return
	}
}

// externBody reports a method declared extern in a class that no out-of-block
// declaration gives a body (LRM 8.24).
func (c *checker) externBody(cl *ast.Class, name, scope string, prototype, pure bool, at ast.Position) {
	if prototype && !pure && scope == "" && !c.externalDefinitions()[qualKey(cl.Name, name)] {
		c.errorf(diag.CodeClassRule, "8.24", at, "method %q of class %q is declared extern but never defined", name, cl.Name)
	}
}

// overrides checks a method against the virtual method of a base class it
// overrides: the same number of arguments, with the same names and directions,
// and a return type that matches (LRM 8.20). Types of classes are left to the
// type check, as a derived class is a match for its base.
func (c *checker) overrides(cs *Scope, cl *ast.Class, name, scope string, ret ast.Type, args []ast.Arg, at ast.Position) {
	if cs == nil || scope != "" || name == "new" || c.m.hasOpenBase(cs) {
		return
	}
	var base *ast.Function
	var task *ast.Task
	for sc, i := c.m.superScope(cs), 0; sc != nil && i < baseChainLimit && base == nil && task == nil; sc, i = c.m.superScope(sc), i+1 {
		k, ok := sc.Node.(*ast.Class)
		if !ok {
			return
		}
		for _, d := range k.Body {
			switch n := d.(type) {
			case *ast.Function:
				if sameName(n.Name, name) && n.Scope == "" {
					base = n
				}
			case *ast.Task:
				if sameName(n.Name, name) && n.Scope == "" {
					task = n
				}
			}
		}
	}
	var bargs []ast.Arg
	var bret ast.Type
	switch {
	case base != nil && (base.Virtual || base.Pure):
		bargs, bret = base.Args, base.ReturnType
	case task != nil && (task.Virtual || task.Pure):
		bargs = task.Args
	default:
		return
	}
	bargs, args = inheritedArgs(bargs), inheritedArgs(args)
	if len(bargs) != len(args) {
		c.errorf(diag.CodeClassRule, "8.20", at, "virtual method %q has %d arguments, not the %d of the method it overrides", name, len(args), len(bargs))
		return
	}
	for i := range args {
		switch {
		case !ident.Same(args[i].Name, bargs[i].Name):
			c.errorf(diag.CodeClassRule, "8.20", at, "argument %q of virtual method %q is %q in the method it overrides", args[i].Name, name, bargs[i].Name)
			return
		case dir(args[i].Direction) != dir(bargs[i].Direction):
			c.errorf(diag.CodeClassRule, "8.20", at, "argument %q of virtual method %q has a different direction from the method it overrides", args[i].Name, name)
			return
		}
	}
	for i := range args {
		if builtinReturn(args[i].Type) && builtinReturn(bargs[i].Type) && typeText(args[i].Type) != typeText(bargs[i].Type) {
			c.errorf(diag.CodeClassRule, "8.20", at, "argument %q of virtual method %q is %s, not %s as in the method it overrides", args[i].Name, name, typeText(args[i].Type), typeText(bargs[i].Type))
			return
		}
	}
	if base != nil && builtinReturn(ret) && builtinReturn(bret) && typeText(ret) != typeText(bret) {
		c.errorf(diag.CodeClassRule, "8.20", at, "virtual method %q returns %s, not %s as the method it overrides does", name, typeText(ret), typeText(bret))
	}
}

func dir(d ast.Direction) ast.Direction {
	if d == ast.DirUnspecified {
		return ast.DirInput
	}
	return d
}

// builtinReturn reports whether t is a built-in type of a fixed spelling, which
// a return type of a method that overrides can only match by being the same.
func builtinReturn(t ast.Type) bool {
	switch t.Name {
	case "", "void", "int", "bit", "logic", "reg", "byte", "shortint", "longint", "integer", "time", "real", "shortreal", "realtime", "string", "chandle", "event":
		return t.Inline == nil && t.TypeRef == nil && t.PackageQualifier == ""
	}
	return false
}
