package parser

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseVariableOrInstantiation handles the one genuinely ambiguous top-
// level shape this parser has to resolve: "Foo bar ..." starting with a
// plain identifier could be a variable declaration using a typedef'd
// type ("Foo bar;") or a module/interface/program instantiation
// ("Foo bar(...);"). Resolved with bounded lookahead, no backtracking:
// parse the type-like prefix and an optional "#(...)" parameter override
// list (only legal for an instantiation -- its presence alone settles
// the question), split the remaining comma-separated entries the same
// way every other list in this parser is split, and decide instance-vs-
// declarator from the shape of the FIRST entry alone -- SV doesn't allow
// mixing the two within one statement, so every entry gets treated the
// same way once the first settles it.
func (p *parser) parseVariableOrInstantiation() ([]ast.Decl, bool) {
	typeNameTok := p.peek()
	typ := p.parseTypeBase()
	if typ.Name == "" {
		return nil, false // dispatch already confirmed a KindIdent; defensive
	}

	// A UDP instantiation may have a strength and a delay without
	// parentheses (LRM 29.8).
	var strength []string
	if p.peek().Kind == token.KindLParen && strengthKeywords[p.peekAt(1).Text] {
		strength = p.parseStrength(driveStrength)
	}
	var delay []ast.Expr
	if p.peek().Kind == token.KindHash && p.peekAt(1).Kind != token.KindLParen {
		delay = p.parseDelay3()
	}

	var paramOverrides []ast.ParamOverride
	hasParamOverrides := p.peek().Kind == token.KindHash
	if hasParamOverrides {
		paramOverrides = p.parseParamOverrideList()
		if p.absorbClassScope(&typ, paramOverrides) {
			// "cls #(8)::inner_t v;" -- a type inside a parameterized class,
			// so a variable declaration, never an instantiation.
			paramOverrides = nil
			hasParamOverrides = false
			typ.PackedDims = p.parseDims()
		}
	} else {
		// Packed dims only apply to a variable's type -- an instantiation
		// has no such position for them, and a '[' right after a
		// confirmed '#(...)' would actually belong to an instance array
		// dimension on a specific instance instead, parsed per-entry
		// below.
		typ.PackedDims = p.parseDims()
	}

	groups, closed := p.splitDeclaratorsToSemi()
	if !closed {
		p.errorf(p.peek(), "6.8", "unterminated declaration, expected ';'")
	}

	// From here on the statement has been consumed, so every exit reports
	// ok=true even when nothing could be built from it -- see
	// parseVariableDeclQualified for why "consumed but empty" must not look
	// like "didn't recognize anything here". splitByComma always
	// flushes at least one group, so groups[0] is safe to index.
	// firstGroupLooksLikeInstance is authoritative on its own: a "#( ... )"
	// prefix does NOT settle the question, because a parameterized class
	// type declaration ("my_class #(8) obj;", everywhere in UVM-style code)
	// has the identical prefix and is a variable, not an instantiation.
	// Only the declarator's own shape distinguishes them -- an instance
	// always has "name [dims] (", a type declarator never does.
	if firstGroupLooksLikeInstance(groups[0]) {
		inst := &ast.Instantiation{ModuleType: typ.Name, ParamOverrides: paramOverrides, Strength: strength, Delay: delay}
		inst.Position = p.namePosition(typeNameTok)
		for _, g := range groups {
			if instance, ok := p.parseInstanceGroup(g); ok {
				inst.Instances = append(inst.Instances, instance)
			}
		}
		if len(inst.Instances) == 0 {
			return nil, true
		}
		return []ast.Decl{inst}, true
	}

	// "nt #3 n;" declares a net of a user-defined net type with a delay (LRM
	// 6.7, net_declaration); only a strength is left to an instance.
	if strength != nil {
		p.errorf(typeNameTok, "28.3", "expected an instance after the strength")
	}
	if paramOverrides != nil {
		typ.ParamOverrides = paramOverrides // else those of the last class of "C #(1)::D #(2)", already set
	}
	var decls []ast.Decl
	for _, g := range groups {
		if v, ok := p.parseVariableDeclarator(g, typ); ok {
			if len(decls) > 0 {
				v.Delay = cloneExprs(delay)
			} else {
				v.Delay = delay
			}
			decls = append(decls, v)
		}
	}
	return decls, true
}

// firstGroupLooksLikeInstance reports whether an already-comma-isolated
// group has the shape "name [dims] ( connections )" (an instantiation
// instance) rather than "name [dims] [= initial]" (a variable
// declarator) -- distinguished by whether a '(' follows the name and any
// array dimensions.
func firstGroupLooksLikeInstance(group []preprocessor.Token) bool {
	if len(group) > 0 && group[0].Kind == token.KindLParen {
		return true // an unnamed UDP instance
	}
	i := 0
	if i >= len(group) || group[i].Kind != token.KindIdent {
		return false
	}
	i++
	for i < len(group) && group[i].Kind == token.KindLBrack {
		depth := 0
		for i < len(group) {
			switch group[i].Kind {
			case token.KindLBrack:
				depth++
			case token.KindRBrack:
				depth--
			}
			i++
			if depth == 0 {
				break
			}
		}
	}
	return i < len(group) && group[i].Kind == token.KindLParen
}

// parseParamOverrideList parses an instantiation's "#( ... )" parameter
// override list, the cursor expected to be at '#'.
func (p *parser) parseParamOverrideList() []ast.ParamOverride {
	p.advance() // '#'
	if p.peek().Kind != token.KindLParen {
		p.errorf(p.peek(), "23.10.2", "expected '(' after '#'")
		return nil
	}
	p.advance() // '('

	// Bounded at the closing ')' or, if it is missing, the statement's ';' --
	// see parenGroupEnd. (The splitter itself cannot make that call: in a macro
	// argument a ';' is ordinary text.)
	limit := p.toks[:p.parenGroupLimit()]
	groups, newPos, closed := preprocessor.SplitBalancedArgs(limit, p.pos)
	ends := groupEnds(limit[p.pos:newPos], len(groups))
	p.pos = newPos
	if !closed {
		p.errorf(p.peek(), "23.10.2", "unterminated parameter override list")
	}
	if isEmptyGroups(groups) {
		return nil
	}
	overrides := make([]ast.ParamOverride, 0, len(groups))
	for i, g := range groups {
		if len(g) == 0 {
			// No override may be left out (LRM A.4.1.1), so the entry is
			// dropped rather than counted as one.
			p.errorf(separatorOf(ends, i), "23.10.2", "empty entry in the parameter overrides")
			continue
		}
		p.namedEntry(g)
		overrides = append(overrides, p.parseParamOverrideGroup(g))
	}
	return overrides
}

// groupEnds returns, for the n groups SplitBalancedArgs made of toks (the
// tokens it consumed), the ',' or ')' that ends each, with the same depth
// rules. A list that is not closed has no token ending its last group.
func groupEnds(toks []preprocessor.Token, n int) []preprocessor.Token {
	ends := make([]preprocessor.Token, 0, n)
	depth := 0
	for _, tok := range toks {
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen:
			if depth == 0 {
				return append(ends, tok)
			}
			depth--
		case token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		case token.KindComma:
			if depth == 0 {
				ends = append(ends, tok)
			}
		}
	}
	return ends
}

// separatorOf is the comma that makes group i an empty entry: the one before
// it, or for a first entry the one after (",a" leaves the first empty).
func separatorOf(ends []preprocessor.Token, i int) preprocessor.Token {
	if i > 0 && i-1 < len(ends) {
		return ends[i-1]
	}
	if len(ends) > 0 {
		return ends[0]
	}
	return preprocessor.Token{}
}

// parseParamOverrideGroup parses one already-isolated "#(...)" entry:
// ".name(value)" (a named override) or a bare "value" (a positional
// override, Name == ""). Position is the name token itself for a named
// override, not the preceding "." -- a consumer needs the name's own
// position to match a query or compute a correct rename edit range (see
// parsePortConnectionGroup, which follows the identical convention).
func (p *parser) parseParamOverrideGroup(group []preprocessor.Token) ast.ParamOverride {
	if len(group) == 0 {
		return ast.ParamOverride{}
	}
	if len(group) >= 2 && group[0].Kind == token.KindDot && group[1].Kind == token.KindIdent {
		name := group[1].Text
		namePos := p.namePosition(group[1])
		if len(group) >= 4 && group[2].Kind == token.KindLParen && group[len(group)-1].Kind == token.KindRParen {
			return ast.ParamOverride{Position: namePos, Name: name, ValueExpr: deferSpan(group[3 : len(group)-1])}
		}
		return ast.ParamOverride{Position: namePos, Name: name}
	}
	// "nt #(1:2:3) n;" gives a net of a user-defined net type a min:typ:max delay
	// (LRM 6.7, delay_control), which this list cannot tell from a class's
	// parameters until the name is known: so a value that is one is kept as such.
	for _, tok := range group {
		if tok.Kind == token.KindColon {
			sub := p.newSubParser(group)
			if e := sub.parseMinTypMax(); sub.pos >= len(sub.toks) && len(sub.errs) == 0 {
				if _, ok := e.(*ast.MinTypMax); ok {
					return ast.ParamOverride{Position: p.tokensSpan(group), ValueExpr: e}
				}
			}
			break
		}
	}
	return ast.ParamOverride{Position: p.tokensSpan(group), ValueExpr: deferSpan(group)}
}

// parseInstanceGroup parses one already-comma-isolated instance:
// name {instance-array-dims} ( connections ).
func (p *parser) parseInstanceGroup(group []preprocessor.Token) (ast.Instance, bool) {
	sub := p.newSubParser(group)
	// A UDP instance needs no name (LRM 29.8); that the thing instantiated is
	// a UDP is checked at elaboration.
	unnamed := sub.peek().Kind == token.KindLParen
	nameTok := sub.peek()
	if !unnamed {
		var ok bool
		if nameTok, ok = sub.expectIdent("23.3.2"); !ok {
			p.mergeErrors(sub)
			return ast.Instance{}, false
		}
	}
	inst := ast.Instance{Position: p.namePosition(nameTok)}
	if !unnamed {
		inst.Name = nameTok.Text
	}
	inst.UnpackedDims = sub.parseDims() // instance array, e.g. "u_leaf[3]"

	if sub.peek().Kind != token.KindLParen {
		p.errorf(nameTok, "23.3.2", "expected '(' to start port connections for instance %q", nameTok.Text)
		p.mergeErrors(sub)
		return inst, true // tolerant -- return what was parsed so far
	}
	sub.advance() // '('
	connGroups, newPos, closed := preprocessor.SplitBalancedArgs(sub.toks, sub.pos)
	ends := groupEnds(sub.toks[sub.pos:newPos], len(connGroups))
	sub.pos = newPos
	if !closed {
		p.errorf(nameTok, "23.3.2", "unterminated port connection list for instance %q", nameTok.Text)
	}
	for i, g := range connGroups {
		connGroups[i] = p.dropAttributes(g)
	}
	if !isEmptyGroups(connGroups) {
		// A position may be left empty, but a list of names has no gaps
		// (LRM 23.3.2.1, 23.3.2.2): an empty entry among names is reported at
		// its comma and dropped, so it is not taken for a positional one.
		named := slices.ContainsFunc(connGroups, func(g []preprocessor.Token) bool {
			return len(g) > 0 && (g[0].Kind == token.KindDot || g[0].Kind == token.KindDotStar)
		})
		if named && unnamed {
			p.errorf(nameTok, "23.3.2.2", "an instance with named connections needs a name")
		}
		inst.Connections = make([]ast.PortConnection, 0, len(connGroups))
		for i, cg := range connGroups {
			if len(cg) == 0 && named {
				p.errorf(separatorOf(ends, i), "23.3.2.2", "empty entry in the named port connections of instance %q", nameTok.Text)
				continue
			}
			p.namedEntry(cg)
			c := p.parsePortConnectionGroup(cg)
			if len(cg) == 0 && i < len(ends) {
				// An empty position spans the ',' or ')' that ends it.
				c.Position = p.namePosition(ends[i])
			}
			inst.Connections = append(inst.Connections, c)
		}
	}
	if closed && sub.pos < len(sub.toks) {
		sub.errorf(sub.peek(), "23.3.2", "expected ',' or ';' after instance %q", nameTok.Text)
	}
	p.mergeErrors(sub)
	return inst, true
}

// dropAttributes removes the attribute instances, "(* name [= value] *)",
// that lead a port connection (LRM A.4.1.1: { attribute_instance } before a
// named or an ordered connection). Like those before a declaration, they
// are not kept; their shape is checked as skipAttributeInstances does.
func (p *parser) dropAttributes(g []preprocessor.Token) []preprocessor.Token {
	for len(g) > 0 && g[0].Kind == token.KindAttrOpen {
		end := slices.IndexFunc(g, func(t preprocessor.Token) bool { return t.Kind == token.KindAttrClose })
		if end < 0 {
			p.errorf(g[0], "5.12", "unterminated attribute")
			return nil
		}
		if !attributeList(g[1:end]) {
			p.errorf(g[0], "5.12", "expected \"name [= value]\" in an attribute")
		}
		g = g[end+1:]
	}
	return g
}

// parsePortConnectionGroup parses one already-isolated port connection:
// ".*" (wildcard), ".name" (implicit shorthand), ".name(expr)" (explicit,
// possibly empty for an intentionally unconnected port), or a bare
// expression (positional, Name == ""). Position is the name token itself
// for a named connection, not the preceding "." -- a consumer needs the
// name's own position to match a query or compute a correct rename edit
// range.
func (p *parser) parsePortConnectionGroup(group []preprocessor.Token) ast.PortConnection {
	if len(group) == 0 {
		return ast.PortConnection{}
	}
	if group[0].Kind == token.KindDotStar {
		return ast.PortConnection{Position: p.tokensSpan(group[:1]), Wildcard: true}
	}
	if group[0].Kind == token.KindDot && len(group) >= 2 && group[1].Kind == token.KindIdent {
		name := group[1].Text
		namePos := p.namePosition(group[1])
		if len(group) >= 4 && group[2].Kind == token.KindLParen && group[len(group)-1].Kind == token.KindRParen {
			return ast.PortConnection{Position: namePos, Name: name, ConnExpr: deferSpan(group[3 : len(group)-1])}
		}
		if len(group) >= 3 && group[2].Kind == token.KindLParen {
			// A '(' with no clean matching trailing ')' detected (malformed) --
			// treat everything after '(' as the expression anyway, tolerant.
			return ast.PortConnection{Position: namePos, Name: name, ConnExpr: deferSpan(group[3:])}
		}
		return ast.PortConnection{Position: namePos, Name: name, Implicit: true}
	}
	return ast.PortConnection{Position: p.tokensSpan(group), ConnExpr: deferSpan(group)}
}

// namedEntry reports what stands between the name of ".name(...)" and its
// parenthesis, in a port connection or a parameter override (LRM A.4.1.1).
func (p *parser) namedEntry(g []preprocessor.Token) {
	if len(g) >= 3 && g[0].Kind == token.KindDot && g[1].Kind == token.KindIdent && g[2].Kind != token.KindLParen {
		p.errorf(g[2], "23.3.2.2", "expected '(' after the name %q, found %q", g[1].Text, g[2].Text)
	}
}
