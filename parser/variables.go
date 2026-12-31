package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// dataTypeKeywords are the builtin type keywords that can start a
// variable/net declaration at the dispatch level (parseDecl) -- an
// identifier starting a declaration is ambiguous with a module
// instantiation and is resolved by parseVariableOrInstantiation.
var dataTypeKeywords = map[string]bool{
	"logic": true, "bit": true, "reg": true,
	"wire": true, "tri": true, "tri0": true, "tri1": true, "triand": true, "trior": true, "trireg": true,
	"wand": true, "wor": true, "uwire": true, "supply0": true, "supply1": true,
	"int": true, "integer": true, "byte": true, "shortint": true, "longint": true,
	"real": true, "shortreal": true, "realtime": true, "time": true,
	"string": true, "chandle": true, "event": true,
	"interconnect": true, // LRM 6.6.8 -- a net with no data type, only for connecting ports
	"signed":       true, "unsigned": true,
	"genvar": true, // LRM 27.4 -- a generate for-loop's index variable, declared like any other variable outside the loop header itself
}

// netTypeKeywords are the net types (LRM 6.7.1's net_type) that may
// precede a data type rather than being one: "net_port_type ::=
// [net_type] data_type_or_implicit" (LRM 23.2.2.3). Deliberately its own
// set rather than a subset check against dataTypeKeywords, which also
// holds "logic", "int", "signed" and friends -- none of those may ever be
// swallowed as a leading qualifier.
var netTypeKeywords = map[string]bool{
	"wire": true, "tri": true, "tri0": true, "tri1": true, "triand": true, "trior": true, "trireg": true,
	"wand": true, "wor": true, "uwire": true, "supply0": true, "supply1": true,
}

// nonTypeNameQualifiers are keywords that occupy the slot a data type
// would, and lex as type-name tokens, but qualify a type rather than being
// one: LRM 6.9.2's "vectored"/"scalared" net qualifiers, and the signing
// qualifiers parseTypeBase consumes on their own. A net-type keyword
// followed by one of these is still naming its OWN type ("tri1 scalared
// [15:0] a"), so the [net_type] data_type shape must not claim it.
var nonTypeNameQualifiers = map[string]bool{
	"signed": true, "unsigned": true, "vectored": true, "scalared": true,
}

func isVariableStartKeyword(text string) bool {
	return dataTypeKeywords[text] || aggregateKeywords[text]
}

// parseVariableDecl parses a net/variable declaration statement, which
// can declare several names at once sharing one type -- "logic [7:0] a,
// b, c;" becomes three ast.Variable nodes. Unlike a port or parameter
// entry, there's no implicit/explicit-type ambiguity to resolve here:
// parseDecl only calls this once it has already confirmed a builtin type
// keyword starts the statement.
func (p *parser) parseVariableDecl() ([]ast.Decl, bool) {
	if s := p.peek(); s.Kind == token.KindKeyword && (s.Text == "signed" || s.Text == "unsigned") {
		p.errorf(s, "6.8", "a declaration needs a type or \"var\" before %q", s.Text)
	}
	return p.parseVariableDeclQualified(false, false, false, false)
}

// parseVariableDeclQualified is parseVariableDecl generalized with
// explicit rand/randc/static qualifiers, for a class property ("rand
// bit [7:0] payload;", "static int count;"). Unlike the plain builtin-
// type-keyword dispatch, the type here can also be an identifier (a
// class/typedef name, e.g. "rand packet_t pkt;") -- parseTypeBase
// already accepts either generically, and a qualifier keyword is itself
// an unambiguous enough signal (never a module instantiation) that this
// doesn't need the general identifier-vs-instantiation disambiguation
// parseVariableOrInstantiation performs.
func (p *parser) parseVariableDeclQualified(isRand, isRandC, isStatic, implicitType bool) ([]ast.Decl, bool) {
	netType := p.peek().Text
	isNet := p.consumeNetTypeQualifier()
	if !isNet {
		netType = ""
	}
	// The strength and the vectored or scalared qualifier that come before the
	// data type (LRM 6.7), which consumeNetTypeQualifier looked past.
	var qualifier string
	var strength []string
	if isNet {
		qualifier, strength = p.parseNetPrefix()
	}
	var typ ast.Type
	if implicitType {
		typ = ast.Type{Position: p.namePosition(p.peek())}
		typ.Signed, typ.Unsigned = p.consumeSignedUnsigned()
	} else {
		typ = p.parseDataType()
	}
	// Without a data type after it the net type is itself what parseDataType
	// read, and the strength and qualifier still follow it.
	netIsType := !isNet && netTypeKeywords[typ.Name]
	isNet = isNet || netTypeKeywords[typ.Name] || typ.Name == "interconnect"
	suffixQualifier, suffixStrength, delay := p.parseNetSuffix(&typ, isNet, netIsType)
	if suffixQualifier != "" {
		if qualifier != "" {
			p.errorf(p.toks[p.pos-1], "6.7", "%q follows %q: a net has one", suffixQualifier, qualifier)
		}
		qualifier = suffixQualifier
	}
	strength = append(strength, suffixStrength...)

	groups, closed := p.splitDeclaratorsToSemi()
	if !closed {
		p.errorf(p.peek(), "6.8", "unterminated variable declaration, expected ';'")
	}

	var decls []ast.Decl
	for _, group := range groups {
		if v, ok := p.parseVariableDeclarator(group, typ); ok {
			v.IsRand = isRand
			v.IsRandC = isRandC
			v.IsStatic = isStatic
			v.NetType = netType
			v.NetQualifier = qualifier
			v.DriveStrength = strength
			// A trailing '=' already has a syntax error. Keep the broken
			// assignment so it does not also look absent under LRM 6.3.2.
			if len(strength) == 2 && v.InitialExpr == nil && len(group) > 1 && group[len(group)-1].Kind == token.KindAssign {
				bad := &ast.BadExpr{}
				bad.SetPos(p.namePosition(group[len(group)-1]))
				v.InitialExpr = bad
			}
			// One delay serves every name in the statement, but each Variable
			// owns its copy so the tree has no shared nodes.
			v.Delay = delay
			if len(decls) > 0 {
				v.Delay = cloneExprs(delay)
			}
			decls = append(decls, v)
		}
	}
	// ok=true even with nothing to show for it: the statement was consumed
	// through its ';' above, so this is "parsed, produced no declarations",
	// not "didn't recognize anything here". Reporting failure instead would
	// send parseBody into recover() at a cursor that has already moved past
	// this statement, eating whatever follows -- see parseBody's own guard.
	// Every group that failed already recorded its own error via
	// parseVariableDeclarator, so nothing goes unreported.
	return decls, true
}

// strengthKeywords are the drive strengths (LRM 28.11) and charge strengths
// (LRM 28.16) that can appear in a net declaration's "( ... )".
var strengthKeywords = map[string]bool{
	"supply0": true, "strong0": true, "pull0": true, "weak0": true, "highz0": true,
	"supply1": true, "strong1": true, "pull1": true, "weak1": true, "highz1": true,
	"small": true, "medium": true, "large": true,
}

// parseNetSuffix parses what follows a net declaration's type, in the order
// net_declaration gives (LRM 6.7, Annex A.2.1.3): when the net type is itself
// the type (netIsType, "wire scalared [3:0] a"), a drive or charge strength and
// then a "vectored" or "scalared" qualifier; the signing and packed dimensions
// of an implicit data type ("tri1 scalared signed [15:0] a"); and last a delay
// "#10" or "#(1, 2, 3)", which only a net takes (isNet). Each is optional and
// at most once, and one out of order is left for the declarator to report, as
// a delay before the dimensions is ("wire #3 [1:0] a").
func (p *parser) parseNetSuffix(typ *ast.Type, isNet, netIsType bool) (qualifier string, strength []string, delay []ast.Expr) {
	// parseDataType may already have taken a signing or dimensions that came
	// first, and the strength and qualifier cannot follow them.
	if netIsType && !typ.Signed && !typ.Unsigned && len(typ.PackedDims) == 0 {
		if tok := p.peek(); tok.Kind == token.KindLParen && p.peekAt(1).Kind == token.KindKeyword && strengthKeywords[p.peekAt(1).Text] {
			strength = p.parseStrength(netStrength)
		}
		qualifier = p.parseNetQualifier("")
	}
	if tok := p.peek(); tok.Kind == token.KindKeyword && (tok.Text == "signed" || tok.Text == "unsigned") && len(typ.PackedDims) == 0 {
		if typ.Signed || typ.Unsigned {
			p.errorf(tok, "6.7", "the signing is given twice")
		}
		typ.Signed, typ.Unsigned = p.consumeSignedUnsigned()
	}
	if p.peek().Kind == token.KindLBrack && len(typ.PackedDims) == 0 {
		typ.PackedDims = p.parseDims()
	}
	if isNet && p.peek().Kind == token.KindHash {
		// "interconnect implicit_data_type [ # delay_value ]": one value, with no
		// parentheses and no list of three (LRM 6.7).
		if typ.Name == "interconnect" && p.peekAt(1).Kind == token.KindLParen {
			p.errorf(p.peek(), "6.7", "an interconnect net takes a single delay value, without parentheses")
		}
		delay = p.parseDelay3()
	}
	// What net_declaration puts earlier is reported where it stands, so the
	// declarator after it is not blamed for it.
	if isNet {
		switch tok := p.peek(); {
		case tok.Kind == token.KindKeyword && (tok.Text == "vectored" || tok.Text == "scalared"):
			p.errorf(tok, "6.7", "%q comes before the data type", tok.Text)
			p.advance()
		case tok.Kind == token.KindLBrack && delay != nil:
			p.errorf(tok, "6.7", "the packed dimensions come before the delay")
			p.parseDims()
		}
	}
	return qualifier, strength, delay
}

// parseNetQualifier reads a "vectored" or "scalared" and reports a second one,
// a net having only one (LRM 6.7). It returns the one it read, or have.
func (p *parser) parseNetQualifier(have string) string {
	for {
		tok := p.peek()
		if tok.Kind != token.KindKeyword || (tok.Text != "vectored" && tok.Text != "scalared") {
			return have
		}
		if have != "" {
			p.errorf(tok, "6.7", "%q follows %q: a net has one", tok.Text, have)
		}
		have = tok.Text
		p.advance()
	}
}

// parseNetPrefix reads the strength and the vectored or scalared qualifier
// written between a net type and its data type, "wire (strong0, pull1)
// scalared logic [3:0] n" (LRM 6.7). Either may be absent, and a qualifier
// is the one the declaration has.
func (p *parser) parseNetPrefix() (qualifier string, strength []string) {
	if tok := p.peek(); tok.Kind == token.KindLParen && p.peekAt(1).Kind == token.KindKeyword && strengthKeywords[p.peekAt(1).Text] {
		strength = p.parseStrength(netStrength)
	}
	return p.parseNetQualifier(""), strength
}

type strengthKind int

const (
	driveStrength strengthKind = iota
	netStrength
	pullStrength
)

// A drive strength is a pair. Net declarations also admit a charge strength
// (LRM A.2.1.3, A.2.2.2), and pull gates have their own singleton forms
// (LRM A.3.2). Leave the net type and pull polarity checks to sema.
func (p *parser) parseStrength(kind strengthKind) []string {
	open := p.advance()
	var out []string
	afterComma := false
	for {
		tok := p.peek()
		if tok.Kind != token.KindKeyword || !strengthKeywords[tok.Text] {
			if afterComma {
				p.errorf(tok, "10.3.4", "expected a strength after ',', found %s", describeTok(tok))
			}
			break
		}
		afterComma = false
		out = append(out, tok.Text)
		p.advance()
		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance()
		afterComma = true
	}
	if !p.expectKind("10.3.4", token.KindRParen, "')' to close the drive strength") || afterComma || len(out) == 2 {
		return out
	}
	if kind == pullStrength {
		if len(out) != 1 {
			p.errorf(open, "A.3.2", "expected one or two pull strengths, got %d", len(out))
		}
		return out
	}
	if kind == netStrength && len(out) == 1 {
		switch out[0] {
		case "small", "medium", "large":
			return out
		}
	}
	p.errorf(open, "A.2.2.2", "expected two drive strengths, got %d", len(out))
	return out
}

// parseDelay3 parses "#10", "#d", "#1.5ns", or "#(rise, fall, turnoff)" (LRM
// 28.16), the cursor on '#'. A parenthesised value may be a min:typ:max triple.
func (p *parser) parseDelay3() []ast.Expr {
	p.advance() // '#'
	if p.peek().Kind != token.KindLParen {
		return []ast.Expr{p.parsePrimary()} // a plain delay value, not an expression: "#10 w" must stop before w
	}
	p.advance() // '('
	var out []ast.Expr
	for {
		out = append(out, p.parseMinTypMax())
		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance()
	}
	p.expectKind("28.16", token.KindRParen, "')' to close the delay")
	if len(out) > 3 {
		p.errorf(p.toks[p.pos-1], "28.16", "a delay takes at most three values")
	}
	return out
}

// parseMinTypMaxPart parses one of the three expressions of a min:typ:max. A
// timing check event keeps its "&&&" condition out of it (stopTripleAnd), which
// parseExpr would clear as it does inside brackets (LRM 31.5).
func (p *parser) parseMinTypMaxPart() ast.Expr {
	if p.stopTripleAnd {
		return p.parseExprBP(bpLowest)
	}
	return p.parseExpr()
}

// parseMinTypMax parses an expression or "min : typ : max" (LRM 11.11).
func (p *parser) parseMinTypMax() ast.Expr {
	start := p.pos
	e := p.parseMinTypMaxPart()
	if p.peek().Kind != token.KindColon {
		return e
	}
	p.advance()
	typ := p.parseMinTypMaxPart()
	var max ast.Expr
	if p.expectKind("11.11", token.KindColon, "':' in a min:typ:max delay") {
		max = p.parseMinTypMaxPart()
	} else {
		max = p.emptyBad()
	}
	return finish(p, start, &ast.MinTypMax{Min: e, Typ: typ, Max: max})
}

// parseNettype parses a user-defined net type declaration (LRM 6.6.7):
// "nettype data_type name [with resolve_function];", the cursor on "nettype".
func (p *parser) parseNettype() (ast.Decl, bool) {
	p.advance() // "nettype"
	typ, nameTok, ok := p.parseTypeAndName()
	if !ok {
		return nil, false
	}
	if typ.Name == "" && typ.Inline == nil && typ.TypeRef == nil {
		p.errorf(nameTok, "6.6.7", "expected a data type before the net type name %q", nameTok.Text)
	}
	nt := &ast.Nettype{Name: nameTok.Text, Type: typ}
	nt.Position = p.namePosition(nameTok)

	if p.peek().Kind == token.KindKeyword && p.peek().Text == "with" {
		p.advance()
		// The resolution function may be package-qualified: pkg::resolve.
		for {
			fn, ok := p.expectIdent("6.6.7")
			if !ok {
				break
			}
			nt.ResolveFunc += fn.Text
			if p.peek().Kind != token.KindColonColon {
				break
			}
			p.advance()
			nt.ResolveFunc += "::"
		}
	}
	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "6.6.7", "expected ';' after net type declaration")
	}
	return nt, true
}

// parseVariableDeclarator parses one already-comma-isolated declarator:
// name {unpacked-dims} [= initial]. Shared with struct/union member
// parsing (see typedef.go), which has the identical shape.
func (p *parser) parseVariableDeclarator(group []preprocessor.Token, typ ast.Type) (*ast.Variable, bool) {
	if len(group) == 0 && p.pos > 0 {
		// "T ;" or "T a, ;": the separator stands where the name should.
		at := p.toks[p.pos-1]
		p.errorf(at, nameClause(at, "6.8"), "expected a name to declare, found %q", at.Text)
		return nil, false
	}
	sub := p.newSubParser(group)
	nameTok, ok := sub.expectIdent("6.8")
	if !ok {
		p.mergeErrors(sub)
		return nil, false
	}
	v := &ast.Variable{Type: typ, Name: nameTok.Text}
	v.Position = p.namePosition(nameTok)
	v.UnpackedDims = sub.parseDims()
	if sub.peek().Kind == token.KindAssign {
		eq := sub.advance()
		value := sub.remainingTokens()
		v.InitialExpr = deferSpan(value)
		sub.requireValue(eq, value)
	} else if sub.pos < len(sub.toks) {
		// Anything left unconsumed here (not a '[', not a '=') is
		// malformed -- e.g. a stray extra identifier with no separating
		// comma. Recorded rather than silently discarded, since the
		// group-splitting model this parser uses throughout otherwise
		// has no other way to notice trailing garbage within one already-
		// isolated declarator.
		p.errorf(sub.peek(), "6.8", "unexpected trailing tokens after declaration of %q", nameTok.Text)
	}
	p.mergeErrors(sub)
	return v, true
}

// parseParameterDecl parses a body-level "parameter"/"localparam"
// declaration (as opposed to a parameter port list entry, see
// parseParamPortEntry in ports.go, where an entry may also begin a new
// declaration without repeating the keyword). A single statement can declare
// several names, which share ONE type resolved (implicit-vs-explicit, same
// ambiguity and rewind approach as parseTypeAndName) from the first
// declarator only: "parameter int A = 1, B = 2;" declares both A and B as
// int, as the list_of_param_assignments of LRM A.2.1.1 shares one
// data_type_or_implicit. A port list continuation behaves the same way.
func (p *parser) parseParameterDecl() ([]ast.Decl, bool) {
	isLocal := p.peek().Text == "localparam"
	isSpec := p.peek().Text == "specparam"
	p.advance() // "parameter"/"localparam"/"specparam"

	typ, nameTok, forward, ok := p.parseParamTypeAndName()
	if !ok {
		return nil, false
	}
	// A "type" parameter (LRM 6.20.3, "parameter type name = logic;") has a
	// type as its default, often a keyword, which collectExprUntil would take
	// for the next declaration.
	collectDefault := p.collectExprUntil
	if typ.Name == "type" {
		collectDefault = p.collectTypeDefault
	}

	makeParam := func(nameTok preprocessor.Token) *ast.Parameter {
		param := &ast.Parameter{IsLocal: isLocal, IsSpecparam: isSpec, Type: typ, Name: nameTok.Text, Forward: forward}
		param.Position = p.namePosition(nameTok)
		return param
	}

	first := makeParam(nameTok)
	first.UnpackedDims = p.parseDims()
	if p.peek().Kind == token.KindAssign {
		eq := p.advance()
		value := collectDefault(token.KindComma, token.KindSemi)
		first.Assigned = true
		first.DefaultExpr = deferSpan(value)
		p.requireValue(eq, value)
	}
	decls := []ast.Decl{first}

	for p.peek().Kind == token.KindComma {
		p.advance()
		nt, ok := p.expectIdent("6.20.1")
		if !ok {
			break
		}
		next := makeParam(nt)
		next.UnpackedDims = p.parseDims()
		if p.peek().Kind == token.KindAssign {
			eq := p.advance()
			value := collectDefault(token.KindComma, token.KindSemi)
			next.Assigned = true
			next.DefaultExpr = deferSpan(value)
			p.requireValue(eq, value)
		}
		decls = append(decls, next)
	}

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "6.20.1", "expected ';' after parameter declaration")
	}
	return decls, true
}

// parseVirtualInterfaceDecl parses a virtual interface handle declaration
// (LRM 25.9): "virtual [interface] IfaceName[.modport] name [, name ...];"
// -- a class property or module-scope variable typed as an interface,
// optionally restricted to one of its modports. The cursor is expected to
// be at "virtual", with the caller (parseDecl's "virtual" dispatch)
// already having ruled out "virtual [interface] class" and "virtual
// function/task".
//
// This can't just be parseVariableDeclQualified with a different prefix
// consumed first: an ordinary variable's type is a single name (plus
// optional pkg::-qualification, handled generically by parseTypeBase),
// but a virtual interface handle's type can carry a ".modport" suffix
// after the interface name, which parseTypeBase has no notion of --
// dot-qualification is otherwise never legal directly after a type name
// this parser recognizes.
func (p *parser) parseVirtualInterfaceDecl() ([]ast.Decl, bool) {
	save, saveErrs := p.pos, len(p.errs)
	typ := p.parseVirtualInterfaceType()
	if typ.Name == "" {
		p.pos, p.errs = save, p.errs[:saveErrs]
		return nil, false
	}
	return p.declareInterfaceNames(typ)
}

// parseInterfacePortDecl parses "ifc.modport name [, name ...];" (LRM 23.2.2.3,
// A.2.1.2 interface_port_declaration), the declaration of a non-ANSI
// interface port, the cursor on the interface name. mergeNonANSIPortDecls
// attaches the type to the header's port of that name.
func (p *parser) parseInterfacePortDecl() ([]ast.Decl, bool) {
	typ := p.parseTypeBase()
	p.advance() // '.'
	typ.Modport = p.advance().Text
	return p.declareInterfaceNames(typ)
}

// declareInterfaceNames parses the declarators after an interface-typed
// declaration's type, through the ';'.
func (p *parser) declareInterfaceNames(typ ast.Type) ([]ast.Decl, bool) {
	typ.PackedDims = p.parseDims()

	groups, closed := p.splitDeclaratorsToSemi()
	if !closed {
		p.errorf(p.peek(), "25.3", "unterminated variable declaration, expected ';'")
	}

	var decls []ast.Decl
	for _, group := range groups {
		if v, ok := p.parseVariableDeclarator(group, typ); ok {
			decls = append(decls, v)
		}
	}
	return decls, true // consumed through ';' -- see parseVariableDeclQualified
}

// parseParamTypeAndName is parseTypeAndName for a parameter, whose "type" may
// be restricted to a kind of type: "parameter type enum E" (IEEE 1800-2023
// 6.20.3).
func (p *parser) parseParamTypeAndName() (typ ast.Type, name preprocessor.Token, forward string, ok bool) {
	if tok := p.peek(); tok.Text == "type" {
		switch kind := p.peekAt(1).Text; {
		case kind == "enum" || kind == "struct" || kind == "union" || kind == "class":
			forward = kind
		case kind == "interface" && p.peekAt(2).Text == "class":
			forward = "interface class"
		}
		if forward != "" {
			typ = ast.Type{Name: "type"}
			typ.Position = p.namePosition(p.advance())
			p.advance()
			if forward == "interface class" {
				p.advance()
			}
			name, ok = p.expectIdent("6.20.1")
			return typ, name, forward, ok
		}
	}
	typ, name, ok = p.parseTypeAndName()
	return typ, name, "", ok
}
