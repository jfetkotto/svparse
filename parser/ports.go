package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parsePortList parses a parenthesised port list as parsePortEntries reads it:
// ANSI declarations, bare names and port expressions (LRM 23.2.1, 23.2.2). It
// serves the forms whose ports are all declared in the list itself (checker,
// UDP, extern and let headers); a module, interface or program header goes
// through parseHeaderPorts, which also tracks body-declared ports.
func (p *parser) parsePortList() []ast.Port {
	ports, _, _ := p.parsePortEntries()
	return ports
}

// parseHeaderPorts parses the port list of a module, interface or program. One
// that begins with a bare name or port expression names ports declared in the
// body, and no later entry may declare one (LRM 23.2.1).
func (p *parser) parseHeaderPorts() (ports []ast.Port, null []int) {
	ports, starts, null := p.parsePortEntries()
	if len(ports) > 0 && !declaresPort(ports[0]) {
		for i := 1; i < len(ports); i++ {
			if declaresPort(ports[i]) {
				p.errorf(starts[i], "23.2.2", "expected a port name: this list began without declarations")
				break
			}
		}
	}
	return ports, null
}

// parsePortEntries parses a port list, and returns the first token of each
// entry beside it, and the places of the null ports (LRM 23.2.2.1).
func (p *parser) parsePortEntries() (ports []ast.Port, starts []preprocessor.Token, null []int) {
	if p.peek().Kind != token.KindLParen {
		return nil, nil, nil
	}
	p.advance() // '('

	groups, newPos, closed := preprocessor.SplitBalancedArgs(p.toks, p.pos)
	ends := groupEnds(p.toks[p.pos:newPos], len(groups))
	p.pos = newPos
	if !closed {
		p.errorf(p.peek(), "23.2.2", "unterminated port list")
	}
	if isEmptyGroups(groups) {
		return nil, nil, nil
	}

	var entries [][]preprocessor.Token // the tokens of each of ports
	empty, declared := -1, false
	for i, group := range groups {
		// "{ attribute_instance } ansi_port_declaration" (LRM A.1.3).
		if bare := p.dropAttributes(group); len(bare) == 0 && len(group) > 0 {
			p.errorf(group[0], "23.2.2", "an attribute must be followed by a port declaration")
			continue
		} else {
			group = bare
		}
		if len(group) == 0 {
			if empty < 0 {
				empty = i // judged below, once the kind of list is known
			}
			null = append(null, i)
			continue
		}
		port, ok := p.parsePortExpression(group)
		if !ok {
			port, ok = p.parsePortEntry(group)
		}
		if ok {
			ports = append(ports, port)
			entries = append(entries, group)
			declared = declared || port.Direction != ast.DirUnspecified || port.Type.Name != ""
		}
	}
	if !declared {
		// In a list of bare names "d[3:0]" selects what the port connects
		// to; it is not a dimension of a port called d.
		for i := range ports {
			if len(ports[i].UnpackedDims) > 0 {
				ref := ast.Port{Ref: parseSpan(entries[i], false, &p.suppressed)}
				ref.Position = p.tokensSpan(entries[i])
				ports[i] = ref
			}
		}
	}
	// A list of bare port names may skip one (LRM 23.2.1); a list of
	// declarations may not.
	if empty >= 0 && declared {
		p.errorf(separatorOf(ends, empty), "23.2.2", "empty entry in the port list")
		null = nil
	}
	for _, e := range entries {
		starts = append(starts, e[0])
	}
	return ports, starts, null
}

// declaresPort reports whether a port list entry says anything of the port
// beyond naming it.
func declaresPort(port ast.Port) bool {
	t := port.Type
	return port.Direction != ast.DirUnspecified || port.Var || port.NetType != "" ||
		t.Name != "" || t.Signed || len(t.PackedDims) > 0 || port.DefaultExpr != nil
}

// parsePortExpression parses the port list entries that are not a declaration:
// "[direction] .name([expr])" and a concatenation "{a, b}" (LRM 23.2.2.1,
// 23.2.2.2). ok is false for anything else.
func (p *parser) parsePortExpression(group []preprocessor.Token) (ast.Port, bool) {
	sub := p.newSubParser(group)
	dir, isVar := sub.consumeDirectionVar()
	port := ast.Port{Direction: dir, Var: isVar}
	rest := group[sub.pos:]
	switch n := len(rest); {
	case n >= 4 && rest[0].Kind == token.KindDot && rest[1].Kind == token.KindIdent &&
		rest[2].Kind == token.KindLParen && rest[n-1].Kind == token.KindRParen:
		port.Explicit, port.Name = true, rest[1].Text
		port.Position = p.namePosition(rest[1])
		if n > 4 {
			port.Ref = parseSpan(rest[3:n-1], false, &p.suppressed)
		}
	case n > 0 && rest[0].Kind == token.KindLBrace:
		port.Position = p.tokensSpan(rest)
		port.Ref = parseSpan(rest, false, &p.suppressed)
	default:
		return ast.Port{}, false
	}
	p.mergeErrors(sub) // a doubled direction
	return port, true
}

// parsePortEntry parses one already-comma-isolated port list entry:
// [direction ["var"]] [type] name {unpacked-dims} [= default]. A port
// that doesn't specify its own direction gets ast.DirUnspecified, not a
// resolved/inherited one -- see ast.Direction's doc comment for why the
// parser doesn't resolve LRM direction inheritance itself.
func (p *parser) parsePortEntry(group []preprocessor.Token) (ast.Port, bool) {
	sub := p.newSubParser(group)
	dir, isVar := sub.consumeDirectionVar()

	typ, nameTok, ok := sub.parseInterfacePortHeader()
	if !ok {
		typ, nameTok, ok = sub.parseTypeAndName()
	}
	if !ok {
		p.mergeErrors(sub)
		return ast.Port{}, false
	}

	port := ast.Port{NetType: sub.netType, Direction: dir, Var: isVar, Type: typ, Name: nameTok.Text}
	port.Position = p.namePosition(nameTok)
	port.UnpackedDims = sub.parseDims()
	if sub.peek().Kind == token.KindAssign {
		eq := sub.advance()
		value := sub.remainingTokens()
		port.DefaultExpr = deferSpan(value)
		sub.requireValue(eq, value)
	} else if sub.pos < len(sub.toks) {
		// Anything left unconsumed here (not a '[', not a '=') is
		// malformed -- e.g. stray trailing tokens from a shape this parser
		// doesn't recognize (see parseInterfacePortHeader: without this
		// check an interface port like "simple_bus.slave sb" would silently
		// discard ".slave sb" and misparse "simple_bus" itself as the port
		// name, with no error to notice it by). Recorded rather than silently
		// discarded, same reasoning as parseVariableDeclarator's identical
		// check.
		p.errorf(sub.peek(), "23.2.2", "unexpected trailing tokens after port %q", nameTok.Text)
	}
	p.mergeErrors(sub)
	return port, true
}

// parseInterfacePortHeader recognizes an interface port's type header
// (LRM 25.3's interface_port_header): either "IfaceName[.modport]" (a
// specific interface type, disambiguated from an ordinary "[type] name"
// port entry by the immediately-following '.') or the generic "interface
// [.modport]" keyword form (any interface type). Both are followed by the
// port's own name -- unlike parseTypeAndName's "[type] name" shape, there
// is no implicit/explicit-type ambiguity to resolve here, since neither
// shape is legal syntax for a plain data-typed port at all.
//
// Reports ok=false, with sub's cursor left untouched, if the group
// doesn't start with either shape -- the caller falls back to
// parseTypeAndName for an ordinary port (including the bare
// "IfaceName name" form with no ".modport", which parseTypeAndName
// already handles correctly: it's lexically identical to any other
// "[type] name" port).
func (sub *parser) parseInterfacePortHeader() (ast.Type, preprocessor.Token, bool) {
	save := sub.pos
	typeTok := sub.peek()

	var typeName string
	switch {
	case typeTok.Kind == token.KindKeyword && typeTok.Text == "interface":
		typeName = "interface"
		sub.advance()
	case typeTok.Kind == token.KindIdent && sub.peekAt(1).Kind == token.KindDot:
		typeName = typeTok.Text
		sub.advance()
	default:
		return ast.Type{}, preprocessor.Token{}, false
	}
	typ := ast.Type{Position: sub.namePosition(typeTok), Name: typeName}

	if sub.peek().Kind == token.KindDot && sub.peekAt(1).Kind == token.KindIdent {
		sub.advance() // '.'
		modportTok := sub.peek()
		sub.advance() // modport name
		typ.Modport = modportTok.Text
	}

	// A plain Kind check, not expectIdent -- this is a shape probe that
	// can legitimately not match (falling back to parseTypeAndName), and
	// expectIdent would record a spurious "expected an identifier" error
	// into sub.errs that the fallback attempt has no way to un-record.
	nameTok := sub.peek()
	if nameTok.Kind != token.KindIdent {
		sub.pos = save
		return ast.Type{}, preprocessor.Token{}, false
	}
	sub.advance()
	return typ, nameTok, true
}

func (p *parser) consumeDirection() ast.Direction {
	dir, _ := p.consumeDirectionVar()
	return dir
}

// consumeDirectionVar consumes a port direction and the "var" after it, and
// reports whether "var" was there.
func (p *parser) consumeDirectionVar() (ast.Direction, bool) {
	var dir ast.Direction
	switch p.peek().Text {
	case "input":
		dir = ast.DirInput
	case "output":
		dir = ast.DirOutput
	case "inout":
		dir = ast.DirInout
	case "ref":
		dir = ast.DirRef
	default:
		return ast.DirUnspecified, false
	}
	p.advance()
	isVar := p.peek().Text == "var" // "output var q": a variable port (LRM 23.2.2.3)
	if isVar {
		p.advance()
	}
	switch next := p.peek(); next.Text {
	case "input", "output", "inout", "ref":
		p.errorf(next, "23.2.2.3", "a port has one direction, found %q", next.Text)
		p.advance()
	}
	return dir, isVar
}

// parsePortDecl parses a non-ANSI port declaration (LRM 23.2.2.3):
// "input/output/inout [net_type|var] data_type_or_implicit
// list_of_port_identifiers;" or "ref [var] data_type list_of_port_identifiers;", giving direction and (optionally) type to
// one or more port names the container's header list already declared
// bare. The cursor is expected to be at the direction keyword -- the
// caller (parseDecl's "input"/"output"/"inout"/"ref" dispatch) already
// confirmed that.
//
// Structurally this is parseParameterDecl's "shared type resolved from
// the first declarator, the rest are plain names" shape, not
// parseVariableDeclQualified's: there's no leading type keyword to
// dispatch on here, so parseTypeAndName's own implicit-vs-explicit-type
// rewind is what correctly reads "input tdi_swj_s;" as an implicit-typed
// bare name rather than misparsing "tdi_swj_s" as a type with no name.
// The resulting PortDecls are merged into the header's own Port entries
// by parseContainer, not modeled as ports themselves -- see PortDecl's
// doc comment.
func (p *parser) parsePortDecl() ([]ast.Decl, bool) {
	dir, isVar := p.consumeDirectionVar()

	p.netType = ""
	typ, nameTok, ok := p.parseTypeAndName()
	netType := p.netType
	if !ok {
		return nil, false
	}

	makePort := func(nameTok preprocessor.Token) *ast.PortDecl {
		pd := &ast.PortDecl{NetType: netType, Direction: dir, Var: isVar, Type: typ, Name: nameTok.Text}
		pd.Position = p.namePosition(nameTok)
		return pd
	}

	initial := func(pd *ast.PortDecl) {
		if p.peek().Kind != token.KindAssign {
			return
		}
		eq := p.advance()
		value := p.collectExprUntil(token.KindComma, token.KindSemi)
		pd.DefaultExpr = deferSpan(value)
		p.requireValue(eq, value)
	}
	first := makePort(nameTok)
	first.UnpackedDims = p.parseDims()
	initial(first)
	decls := []ast.Decl{first}

	for p.peek().Kind == token.KindComma {
		p.advance()
		nt, ok := p.expectIdent("23.2.2.1")
		if !ok {
			break
		}
		next := makePort(nt)
		next.UnpackedDims = p.parseDims()
		initial(next)
		decls = append(decls, next)
	}

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "23.2.2.1", "expected ';' after port declaration")
	}
	return decls, true
}

// parseContainerPortDecl parses a port declaration in a container's body. A
// ref_declaration there takes a variable_port_type: a data type, or var (LRM
// A.2.1.2), so a ref port cannot be left to an implicit type, as the
// tf_port_declaration of a subroutine body can.
func (p *parser) parseContainerPortDecl() ([]ast.Decl, bool) {
	decls, ok := p.parsePortDecl()
	if ok && len(decls) > 0 {
		if pd := decls[0].(*ast.PortDecl); pd.Direction == ast.DirRef && !pd.Var && pd.Type.Name == "" {
			var at preprocessor.Token
			at.File, at.Line, at.Character = pd.File, pd.Line, pd.Character
			p.errorf(at, "23.2.2.3", "a ref port declaration needs a data type or var")
		}
	}
	return decls, ok
}

// parseParamPortList parses a container or class's "#( ... )" parameter
// port list.
func (p *parser) parseParamPortList() []ast.Parameter {
	if p.peek().Kind != token.KindHash {
		return nil
	}
	p.advance() // '#'
	if p.peek().Kind != token.KindLParen {
		p.errorf(p.peek(), "23.2.3", "expected '(' after '#'")
		return nil
	}
	p.advance() // '('

	groups, newPos, closed := preprocessor.SplitBalancedArgs(p.toks, p.pos)
	ends := groupEnds(p.toks[p.pos:newPos], len(groups))
	p.pos = newPos
	if !closed {
		p.errorf(p.peek(), "23.2.3", "unterminated parameter port list")
	}
	if isEmptyGroups(groups) {
		return nil
	}

	var params []ast.Parameter
	for i, group := range groups {
		if len(group) == 0 {
			// Every entry declares a parameter (LRM A.1.3), so "#(int A = 1,)"
			// is reported at its comma.
			p.errorf(separatorOf(ends, i), "23.2.3", "empty entry in the parameter port list")
			continue
		}
		var prev *ast.Parameter
		if n := len(params); n > 0 {
			prev = &params[n-1]
		}
		param, ok := p.parseParamPortEntry(group, prev)
		if ok {
			params = append(params, param)
		}
	}
	return params
}

// parseParamPortEntry parses one already-comma-isolated parameter port
// list entry: [parameter|localparam] [type] name [= default]. The
// leading "parameter"/"localparam" keyword is only required on the
// first entry per the LRM (later entries inherit it); this just consumes
// it if present on any entry, uniformly.
//
// An entry that is only a name, after a type parameter, is the next
// type_assignment of that type_parameter_declaration (LRM 6.20.1, A.2.1.1
// list_of_type_assignments): "type T = int, U = real" declares two type
// parameters. It takes prev's kind, so U is not read as a value parameter.
// Likewise after a value parameter it is the next param_assignment of the
// same parameter_declaration or local_parameter_declaration, which share one
// data_type_or_implicit (and, with a port list's "localparam", locality):
// "int A = 1, B = 2" gives B the type of A, "localparam int A = 1, B = 2"
// makes B local. An entry that repeats the "parameter" keyword starts a new
// non-local declaration and inherits nothing. An entry that merely begins
// with a data type or "type" starts a new declaration with its own type, but
// is still local after a "localparam" (LRM 6.20.4): only the keyword ends the
// run.
func (p *parser) parseParamPortEntry(group []preprocessor.Token, prev *ast.Parameter) (ast.Parameter, bool) {
	sub := p.newSubParser(group)
	isLocal := false
	keyword := false
	switch sub.peek().Text {
	case "parameter":
		sub.advance()
		keyword = true
	case "localparam":
		sub.advance()
		isLocal = true
		keyword = true
	}

	typ, nameTok, forward, ok := sub.parseParamTypeAndName()
	if !ok {
		p.mergeErrors(sub)
		return ast.Parameter{}, false
	}

	if prev != nil && nameTok == group[0] {
		isLocal, typ, forward = prev.IsLocal, prev.Type, prev.Forward
	} else if prev != nil && !keyword {
		// An entry that begins with a data type or "type" but no keyword is a
		// new declaration, yet it stays in the localparam run: LRM 6.20.4 makes
		// every declaration "between a localparam keyword and the next
		// parameter keyword (or the end of the list)" local.
		isLocal = prev.IsLocal
	}

	param := ast.Parameter{IsLocal: isLocal, Type: typ, Name: nameTok.Text, Forward: forward}
	param.Position = p.namePosition(nameTok)
	param.UnpackedDims = sub.parseDims()
	if sub.peek().Kind == token.KindAssign {
		eq := sub.advance()
		value := sub.remainingTokens()
		param.Assigned = true
		param.DefaultExpr = deferSpan(value)
		sub.requireValue(eq, value)
	} else if sub.pos < len(sub.toks) {
		p.errorf(sub.peek(), "23.2.3", "unexpected trailing tokens after parameter %q", nameTok.Text)
	}
	p.mergeErrors(sub)
	return param, true
}

// isEmptyGroups reports whether groups is exactly what SplitBalancedArgs
// returns for a bare "()" -- one single empty group, meaning zero
// entries were actually written, not one blank one.
func isEmptyGroups(groups [][]preprocessor.Token) bool {
	return len(groups) == 1 && len(groups[0]) == 0
}
