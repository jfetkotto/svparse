package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseClass handles "class", "virtual class", "interface class", and
// "virtual interface class", consuming whichever prefix is actually
// present, then a parameter port list, an "extends" clause (each base is a
// class reference with an optional package qualifier and parameter list, see
// parseClassTypeRef, then an optional constructor argument list), and an
// "implements" clause.
func (p *parser) parseClass() (ast.Decl, bool) {
	virtual := false
	if p.peek().Text == "virtual" {
		p.advance()
		virtual = true
	}
	isInterfaceClass := false
	if p.peek().Text == "interface" {
		p.advance()
		isInterfaceClass = true
	}
	p.advance() // "class"
	override, final := p.overrideSpecifiers()
	if override != "" {
		p.errorf(p.peek(), "8.3", "a class takes no \":%s\"", override)
	}

	if t := p.peek().Text; t == "automatic" || t == "static" {
		p.advance() // lifetime (LRM A.1.2), not kept
	}
	nameTok, ok := p.expectIdent("8.3")
	if !ok {
		return nil, false
	}
	cls := &ast.Class{Final: final, Virtual: virtual, IsInterfaceClass: isInterfaceClass, Name: nameTok.Text}
	cls.Position = p.namePosition(nameTok)

	cls.Params = p.parseParamPortList()

	if p.peek().Text == "extends" {
		p.advance()
		// A class extends one base; an interface class may extend several
		// (LRM 8.26.2), so this is a list either way and a stray comma after a
		// class's single base is tolerated rather than derailing the header.
		for {
			base, ok := p.parseClassTypeRef()
			if !ok {
				break
			}
			cls.ExtendsTypes = append(cls.ExtendsTypes, base)
			if len(cls.ExtendsTypes) == 1 {
				cls.Extends = base.Name
				if p.peek().Kind == token.KindLParen {
					p.advance()
					end := p.parenGroupEnd()
					if args := deferSpan(p.toks[p.pos:end]); args != nil {
						cls.ExtendsArgExprs = []ast.Expr{args}
					}
					p.pos = end
					if !p.expectKind("8.3", token.KindRParen, "')' to close the constructor arguments") {
						break // the header is broken; what follows is the class body or the next declaration
					}
				}
			}
			if p.peek().Kind != token.KindComma {
				break
			}
			p.advance()
		}
	}

	if len(cls.ExtendsTypes) > 1 && !cls.IsInterfaceClass {
		p.errorf(p.peek(), "8.13", "a class extends one class, not %d", len(cls.ExtendsTypes))
	}

	if p.peek().Text == "implements" {
		p.advance()
		for {
			iface, ok := p.parseClassTypeRef()
			if !ok {
				break
			}
			cls.ImplementsTypes = append(cls.ImplementsTypes, iface)
			cls.Implements = append(cls.Implements, iface.Name)
			if p.peek().Kind != token.KindComma {
				break
			}
			p.advance()
		}
	}

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "8.3", "expected ';' after class header")
	}

	p.closing = cls.Name
	body, end, _ := p.parseBody("endclass")
	cls.Body = body
	if cls.IsInterfaceClass {
		// It has no data of its own (LRM 8.26.2).
		p.rejectItems(body, "8.26", "a data member is not allowed in an interface class", func(d ast.Decl) bool { _, ok := d.(*ast.Variable); return ok })
		// Its methods are pure virtual prototypes (LRM 8.26.2).
		p.rejectItems(body, "8.26.1", "a method of an interface class is a pure virtual prototype, without a body", func(d ast.Decl) bool {
			switch n := d.(type) {
			case *ast.Function:
				return !n.Pure
			case *ast.Task:
				return !n.Pure
			}
			return false
		})
	}
	cls.EndLine, cls.EndCharacter = end.Line, end.Character
	return cls, true
}

// parseClassTypeRef parses a class reference in an extends or implements
// clause: "Base", "pkg::Base", "Base #(5)", or "pkg::Base #(5, .W(2))". The
// result is a Type (Name is the class, PackageQualifier its scope,
// ParamOverrides its parameter values). The override list is the same tolerant
// raw form an instantiation uses, so unusual expressions inside it never add a
// header error; the fill pass parses them.
func (p *parser) parseClassTypeRef() (ast.Type, bool) {
	nameTok, ok := p.expectIdent("8.25")
	if !ok {
		return ast.Type{}, false
	}
	t := ast.Type{Name: nameTok.Text}
	t.Position = p.namePosition(nameTok)
	for p.peek().Kind == token.KindColonColon {
		p.advance()
		next, ok := p.expectIdent("8.25")
		if !ok {
			return t, true
		}
		if t.PackageQualifier != "" {
			t.PackageQualifier += "::"
		}
		t.PackageQualifier += t.Name
		t.Name = next.Text
		t.Position = p.namePosition(next)
	}
	if p.peek().Kind == token.KindHash && p.peekAt(1).Kind == token.KindLParen {
		t.ParamOverrides = p.parseParamOverrideList()
	}
	return t, true
}

// parseConstraint parses a class constraint block: constraint name
// { ... }, or an out-of-class-body constraint matching an extern
// prototype ("constraint Cls::name { ... }", the constraint counterpart
// to parseFunction/parseTask's own out-of-class method body handling --
// see resolveQualifiedName). The body's extent comes from skipBracedBlock
// (balanced braces); the tokens between the braces are then parsed into
// Constraint.Items by parseConstraintItems. The cursor is expected to be at
// "constraint" itself (a name followed by ';' instead of a body is an
// implicit prototype, LRM 18.5.1) -- any qualifier ("static", or "extern"/"pure" for
// a prototype, see parseConstraintPrototype) is the caller's
// responsibility to consume first, mirroring how parseFunction/parseTask
// expect to start at "function"/"task".
func (p *parser) parseConstraint() (ast.Decl, bool) {
	p.advance() // "constraint"
	override, final := p.overrideSpecifiers()

	nameTok, ok := p.expectIdent("18.5")
	if !ok {
		return nil, false
	}
	nameTok, scope := p.resolveQualifiedName(nameTok)
	c := &ast.Constraint{Scope: scope, Name: nameTok.Text, Override: override, Final: final}
	c.Position = p.namePosition(nameTok)

	if scope == "" && p.peek().Kind == token.KindSemi {
		// "constraint name;" is an implicit external constraint: the same
		// prototype as "extern constraint name;", defined later (LRM 18.5.1).
		c.Prototype = true
		c.EndLine, c.EndCharacter = endOfName(nameTok)
		p.advance()
		return c, true
	}

	open := p.pos
	opens := p.peek().Kind == token.KindLBrace // peek, not p.toks[open]: the block can start at the end of input
	end := p.skipBracedBlock()
	c.EndLine, c.EndCharacter = end.Line, end.Character
	if opens {
		// The tokens between the braces; the closing brace is the last token
		// consumed when the block was terminated.
		to := p.pos
		if end.Kind == token.KindRBrace {
			to--
		}
		c.Items = p.parseConstraintItems(p.toks[open+1 : to])
	}
	return c, true
}

// parseConstraintPrototype parses an "extern constraint name;" / "pure
// constraint name;" prototype (LRM 18.5.1/18.5.2) -- a name and a
// terminating ';', no braced body at all, mirroring parseFunction/
// parseTask's own isPrototype=true shape. The cursor is expected to be
// at "constraint" -- the caller has already consumed "extern"/"pure" and
// any qualifiers between it and "constraint".
func (p *parser) parseConstraintPrototype() (ast.Decl, bool) {
	p.advance() // "constraint"
	override, final := p.overrideSpecifiers()

	nameTok, ok := p.expectIdent("18.5.1")
	if !ok {
		return nil, false
	}
	c := &ast.Constraint{Name: nameTok.Text, Prototype: true, Override: override, Final: final}
	c.Position = p.namePosition(nameTok)
	c.EndLine, c.EndCharacter = endOfName(nameTok)

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "18.5.1", "expected ';' after constraint prototype")
	}
	return c, true
}

// skipBracedBlock consumes a balanced "{ ... }" block, the cursor
// expected to be at the opening '{', and returns the position of the
// closing '}' (or wherever scanning stopped, if unterminated).
func (p *parser) skipBracedBlock() (closeTok preprocessor.Token) {
	if p.peek().Kind != token.KindLBrace {
		p.errorf(p.peek(), "18.5", "expected '{' to start block")
		return p.peek()
	}
	depth := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "18.5", "unterminated block, expected '}'")
			return tok
		}
		switch tok.Kind {
		case token.KindLBrace, token.KindTickLBrace:
			// "'{" opens a brace that "}" closes just like a plain "{" does
			// -- an assignment-pattern literal inside a constraint body would
			// otherwise close the block early on its own "}".
			depth++
		case token.KindRBrace:
			depth--
			if depth == 0 {
				closeTok = tok
				p.advance()
				return closeTok
			}
		}
		p.advance()
	}
}
