package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// Header is the parameter port list and the port list of a design element.
type Header struct {
	Params       []ast.Parameter
	HasParamList bool // one is written, even an empty one (LRM 6.20.1)
	Ports        []ast.Port
	NullPorts    []int // see ast.Container.NullPorts
}

// Header returns the header of def, which has none if it is no module, interface
// or program. With "(.*)" it is that of the extern declaration, which is
// "equivalent to placing the ports (and possibly parameters) of the extern
// declaration on the module" (LRM 23.5): what counts them must not read the
// declaration of def, which has none.
func (m *Model) Header(def *Definition) Header {
	c, ok := def.Decl.(*ast.Container)
	if !ok {
		return Header{}
	}
	s, _ := m.DefinitionScope(def)
	return m.headerOf(s, c)
}

// headerOf is Header for the element c, whose scope is s.
func (m *Model) headerOf(s *Scope, c *ast.Container) Header {
	if c.WildcardPorts {
		if ext := m.externOf(s, c); ext != nil {
			return Header{ext.Params, ext.HasParamList, ext.Ports, ext.NullPorts}
		}
	}
	return Header{c.Params, c.HasParamList, c.Ports, c.NullPorts}
}

// externOf is the extern declaration of c, whose scope is s, or nil: one in an
// element around it comes first, as such a declaration is visible only where it is
// declared (LRM 23.5).
func (m *Model) externOf(s *Scope, c *ast.Container) *ast.ExternContainer {
	if s != nil {
		for p := s.Parent; p != nil; p = p.Parent {
			var body []ast.Decl
			switch n := p.Node.(type) {
			case *ast.Container:
				body = n.Body
			case *ast.GenerateBlock:
				body = n.Body
			}
			if ext := externIn(body, c.Name); ext != nil {
				return ext
			}
		}
	}
	return m.comp.index().externs[key(c.Name)]
}

func externIn(decls []ast.Decl, name string) *ast.ExternContainer {
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.ExternContainer:
			if ident.Same(d.Name, name) {
				return d
			}
		case *ast.GenerateRegion:
			if ext := externIn(d.Body, name); ext != nil {
				return ext
			}
		}
	}
	return nil
}

// NeedsOverride reports whether def has a parameter in its parameter port list
// with no default value. Every instantiation must then override it, so there is
// no implicit instance of def, as a top or as a nested element (LRM 6.20.1).
func (m *Model) NeedsOverride(def *Definition) bool {
	for _, p := range m.Header(def).Params {
		if !p.IsLocal && p.DefaultExpr == nil {
			return true
		}
	}
	return false
}
