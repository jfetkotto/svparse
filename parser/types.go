package parser

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseTypeAndName parses the shared "[type] name" shape used by ports,
// parameters, and variable declarations. It's
// genuinely ambiguous which of "input clk" (implicit type, clk is the
// name) and "input logic clk" (explicit type, logic is the type) applies
// without seeing what comes after the first identifier-like token -- so
// this parses greedily assuming an explicit type is present, and if what
// follows isn't actually a name (an identifier), rewinds and
// reinterprets the whole thing as an implicit-typed bare name instead.
func (p *parser) parseTypeAndName() (ast.Type, preprocessor.Token, bool) {
	if t, nameTok, ok := p.netTypeAndName(); ok {
		return t, nameTok, true
	}

	save, saveErrs := p.pos, len(p.errs)
	t := p.parseDataType()

	if nameTok := p.peek(); nameTok.Kind == token.KindIdent {
		p.advance()
		return t, nameTok, true
	}
	if t.Virtual {
		// A virtual interface type is never the declared name itself. With
		// no interface name either, that error is the one reported.
		if t.Name == "" {
			return t, p.peek(), false
		}
		nameTok, ok := p.expectIdent("6.8")
		return t, nameTok, ok
	}

	// Rewind, and forget any error the speculative parse recorded (an
	// aggregate body can report some; the implicit-type reading will not
	// re-parse it).
	p.pos, p.errs = save, p.errs[:saveErrs]
	if s := p.peek().Text; (s == "signed" || s == "unsigned") && p.peekAt(1).Kind == token.KindIdent {
		// "function unsigned f(...)": an implicit type that is only a signing
		// (LRM A.2.2.1 implicit_data_type), whose name the greedy parse took
		// for a type name.
		t := ast.Type{Position: p.namePosition(p.peek())}
		t.Signed, t.Unsigned = p.consumeSignedUnsigned()
		return t, p.advance(), true
	}
	nameTok, ok := p.expectIdent("6.8")
	return ast.Type{}, nameTok, ok
}

// checkNetReg checks the token immediately after a net type keyword.
// LRM 6.7.1 permits reg after an intervening strength or qualifier, so
// check before looking past those tokens or resolving a typedef.
func (p *parser) checkNetReg() {
	if next := p.peekAt(1); next.Kind == token.KindKeyword && next.Text == "reg" {
		p.errorf(next, "6.7.1", "reg cannot directly follow the net type %q", p.peek().Text)
	}
}

// netTypeAndName parses the "[net_type] data_type name" shape -- LRM
// 23.2.2.3's net_port_type, e.g. "input wire logic [3:0] req". The net
// type is recorded in p.netType and surfaces as NetType on the port or
// variable: ast.Type describes the data type, and "wire logic x" declares the
// very same data type "logic x" does.
//
// Because a net-type keyword is equally valid AS the type ("wire x",
// "uwire w", "wire [3:0] clk"), this is a probe, not a decision: it
// commits only when swallowing the keyword still leaves a NAMED type
// followed by an identifier (a real type name, not one of
// nonTypeNameQualifiers), and otherwise rewinds both the cursor and the
// error list, leaving parseTypeAndName's own greedy path to parse the
// entry exactly as it did before this existed.
func (p *parser) netTypeAndName() (ast.Type, preprocessor.Token, bool) {
	if !netTypeKeywords[p.peek().Text] {
		return ast.Type{}, preprocessor.Token{}, false
	}
	p.checkNetReg()
	savePos, saveErrs := p.pos, len(p.errs)
	p.advance() // the net-type keyword
	if next := p.peek(); netTypeKeywords[next.Text] {
		p.errorf(next, "6.7", "%q is a net type, not a data type", next.Text)
		saveErrs++ // stands, whatever the probe goes on to find
	}

	t := p.parseDataType()
	if t.Name != "" && !nonTypeNameQualifiers[t.Name] {
		if nameTok := p.peek(); nameTok.Kind == token.KindIdent {
			p.advance()
			p.netType = p.toks[savePos].Text
			return t, nameTok, true
		}
	}

	p.pos = savePos
	p.errs = p.errs[:saveErrs]
	return ast.Type{}, preprocessor.Token{}, false
}

// consumeNetTypeQualifier (which reports whether it swallowed the keyword) is netTypeAndName's counterpart for a net
// declaration written as a statement ("wire logic foo;"), where the same
// [net_type] data_type shape is legal. It swallows the net-type keyword
// only when the keyword is qualifying a following data type, not serving
// as the declaration's own type ("uwire w;", "wire [3:0] x;").
//
// Decided by lookahead rather than netTypeAndName's rewind because this
// caller splits declarators only after the type is parsed, so there is no
// single point at which a failed attempt could be backed out: the keyword
// is qualifying something else only if a type-name token follows it and
// that token is itself followed by a declarator's start -- a name, a
// packed dimension, or a "::" package qualifier. nonTypeNameQualifiers are
// excluded despite lexing as type-name tokens, so "wire signed [3:0] x"
// and "tri1 scalared [15:0] a" both name the net type as their type.
func (p *parser) consumeNetTypeQualifier() bool {
	if !netTypeKeywords[p.peek().Text] {
		return false
	}
	p.checkNetReg()
	// A drive or charge strength and a vectored or scalared qualifier may sit
	// between the net type and its data type (LRM 6.7, net_declaration); the
	// data type is what follows them.
	at := 1
	if p.peekAt(at).Kind == token.KindLParen && strengthKeywords[p.peekAt(at+1).Text] {
		at = p.skipBalanced(at)
	}
	for t := p.peekAt(at); t.Kind == token.KindKeyword && (t.Text == "vectored" || t.Text == "scalared"); t = p.peekAt(at) {
		at++
	}
	next := p.peekAt(at)
	if !isTypeNameToken(next) || nonTypeNameQualifiers[next.Text] {
		return false
	}
	// A keyword cannot be the net's name, so it is its data type.
	if next.Kind == token.KindKeyword {
		if netTypeKeywords[next.Text] {
			p.errorf(next, "6.7", "%q is a net type, not a data type", next.Text)
		}
		p.advance()
		return true
	}
	// "wire T [3:0] x" has a type T; "wire x [2]" declares an array x.
	i := at + 1
	for p.peekAt(i).Kind == token.KindLBrack {
		i = p.skipBalanced(i)
	}
	after := p.peekAt(i)
	switch {
	case startsNamedItem(p.toks, p.pos+i): // "wire a" lacking its ';'
		return false
	case after.Kind == token.KindIdent, after.Kind == token.KindHash,
		i == at+1 && after.Kind == token.KindColonColon:
		p.advance()
		return true
	}
	return false
}

// parseDataType parses a data type with its packed dimensions: an anonymous
// struct, union, or enum written in place (parseInlineAggregate), or else a
// named type (parseTypeBase). Every site that reads "type [dims]" before a
// declared name uses this, so an inline aggregate works in a variable, port,
// parameter, argument, return type, and struct member alike.
func (p *parser) parseDataType() ast.Type {
	var t ast.Type
	if tok := p.peek(); tok.Kind == token.KindKeyword && tok.Text == "type" && p.peekAt(1).Kind == token.KindLParen {
		// The type reference operator, "type(a + b)" (LRM 6.23).
		t = ast.Type{Name: "type"}
		t.Position = p.namePosition(tok)
		t.TypeRef, _ = p.parseTypeRef().(*ast.TypeRef)
	} else if p.atAggregate() {
		t, _ = p.parseInlineAggregate() // on failure the error is recorded and t still names the keyword
	} else if tok.Kind == token.KindKeyword && tok.Text == "virtual" && p.peekAt(1).Text != "class" {
		t = p.parseVirtualInterfaceType()
	} else {
		t = p.parseTypeBase()
		p.parseClassTypeSuffix(&t)
	}
	t.PackedDims = p.parseDims()
	if len(t.PackedDims) > 0 && unpackableTypes[t.Name] {
		pos := t.Position
		p.errs = append(p.errs, Error{Clause: "6.9", File: pos.File, Line: pos.Line, Character: pos.Character, Message: fmt.Sprintf("%q takes no packed dimensions", t.Name)})
	}
	return t
}

// parseVirtualInterfaceType parses a virtual interface type, "virtual
// [interface] Name [#(...)] [.modport]" (LRM 25.9, A.2.2.1 data_type), the
// cursor on "virtual". It is a data type like any other, so a typedef, a
// subroutine formal or result, a class property and a type operand all read
// it here.
func (p *parser) parseVirtualInterfaceType() ast.Type {
	p.advance() // "virtual"
	if tok := p.peek(); tok.Kind == token.KindKeyword && tok.Text == "interface" {
		p.advance()
	}
	if p.peek().Kind != token.KindIdent {
		// Only an identifier names an interface; a keyword here is the next
		// item ("typedef virtual" left unfinished above "logic x;").
		p.errorf(p.peek(), "25.9", "expected an interface name after 'virtual', found %s", describeTok(p.peek()))
		return ast.Type{Position: p.namePosition(p.peek()), Virtual: true}
	}
	t := p.parseTypeBase()
	t.Virtual = true
	if p.peek().Kind == token.KindHash && p.peekAt(1).Kind == token.KindLParen {
		t.ParamOverrides = p.parseParamOverrideList()
	}
	if p.peek().Kind == token.KindDot && p.peekAt(1).Kind == token.KindIdent {
		p.advance() // '.'
		t.Modport = p.advance().Text
	}
	return t
}

// unpackableTypes are the built-in types that no packed dimension may follow:
// the integer atom types have their width already, and the rest are not
// vectors (LRM 6.11, 7.4.1).
var unpackableTypes = map[string]bool{
	"byte": true, "shortint": true, "int": true, "longint": true, "integer": true, "time": true,
	"real": true, "shortreal": true, "realtime": true, "string": true, "chandle": true, "event": true,
}

// parseClassTypeSuffix parses the "#( ... )" that follows a user-defined
// class type's name, and the "::name" that may follow that: "cls #(8)" is a
// parameterized class, and "cls #(8)::inner_t" is a type inside one. The
// cursor is after the type name parseTypeBase consumed.
//
// Only an identifier can be a class name. After a keyword type a '#' is
// something else ("wire #(5) w" is a net delay, not a parameter list), so it
// is left for the declaration to deal with.
func (p *parser) parseClassTypeSuffix(t *ast.Type) {
	if t.Name == "" || token.Keywords[t.Name] || p.peek().Kind != token.KindHash || p.peekAt(1).Kind != token.KindLParen {
		return
	}
	overrides := p.parseParamOverrideList()
	if !p.absorbClassScope(t, overrides) {
		t.ParamOverrides = overrides
	}
}

// absorbClassScope handles "::name" after a parameterized class's overrides,
// the cursor on the "::". The class becomes the type's qualifier (keeping its
// overrides as QualifierOverrides) and name becomes the type's Name. It
// reports whether a "::" was there to absorb.
func (p *parser) absorbClassScope(t *ast.Type, overrides []ast.ParamOverride) bool {
	if p.peek().Kind != token.KindColonColon {
		return false
	}
	if overrides == nil {
		overrides = []ast.ParamOverride{} // "C#()::t" is not "C::t" (LRM 8.25.1)
	}
	p.advance() // "::"
	nameTok, ok := p.expectIdent("8.23")
	if !ok {
		t.ParamOverrides = overrides // keep what was parsed; the error is recorded
		return true
	}
	// segs are the classes before the name, each with its overrides.
	var segs []string
	if t.PackageQualifier != "" {
		segs = strings.Split(t.PackageQualifier, "::")
	}
	segs = append(segs, t.Name)
	scope := make([][]ast.ParamOverride, len(segs))
	t.QualifierSegment = len(segs) - 1
	t.QualifierOverrides = overrides
	t.Name = nameTok.Text
	t.Position = p.namePosition(nameTok)
	// Types nest, and each class in the chain may be parameterized:
	// "C #(T)::D #(U)::t" (IEEE 1800-2023 A.2.2.1 class_type). The overrides
	// of the first class are QualifierOverrides, those of the others are
	// ScopeOverrides, and those of the last one ParamOverrides.
	var own []ast.ParamOverride // the overrides of the class t.Name now is
	for {
		if p.peek().Kind == token.KindHash && p.peekAt(1).Kind == token.KindLParen {
			own = p.parseParamOverrideList()
			if p.peek().Kind != token.KindColonColon || p.peekAt(1).Kind != token.KindIdent {
				t.ParamOverrides = own
				break
			}
			if own == nil {
				own = []ast.ParamOverride{}
			}
		}
		if p.peek().Kind != token.KindColonColon || p.peekAt(1).Kind != token.KindIdent {
			break
		}
		p.advance()
		segs = append(segs, t.Name)
		scope = append(scope, own)
		own = nil
		t.Name = p.advance().Text
	}
	t.PackageQualifier = strings.Join(segs, "::")
	// Each class can select its default specialization independently
	// (LRM A.2.2.1, 8.25.1). Keep an empty #() distinct from a bare name.
	for _, o := range scope {
		if o != nil {
			t.ScopeOverrides = scope
		}
	}
	return true
}

// parseTypeBase greedily consumes signed/unsigned and one type name
// (builtin keyword or identifier, optionally package/class-qualified via
// "::"), without deciding whether that name turns out to actually be the
// type or (see parseTypeAndName) the declared name itself.
func (p *parser) parseTypeBase() ast.Type {
	t := ast.Type{Position: p.namePosition(p.peek())}
	t.Signed, t.Unsigned = p.consumeSignedUnsigned()

	nameTok := p.peek()
	if (t.Signed || t.Unsigned) && nameTok.Kind == token.KindIdent && p.peekAt(1).Kind != token.KindColonColon {
		// Only an integer type has a signing (LRM 6.11.3). If this name turns
		// out to be the declared one, the whole attempt is rewound.
		p.errorf(nameTok, "6.11.3", "signed/unsigned cannot qualify the user-defined type %q", nameTok.Text)
	}
	if isTypeNameToken(nameTok) || nameTok.Text == "$unit" && p.peekAt(1).Kind == token.KindColonColon {
		// Any keyword is taken as the name, so that what follows is read as
		// it would be; one that closes a block can never be a type.
		if nameTok.Kind == token.KindKeyword && (nameTok.Text == "end" || isEndKeyword(nameTok.Text)) {
			p.errorf(nameTok, "6.11.3", "expected a type, found %q", nameTok.Text)
		}
		p.advance()
		t.Name = nameTok.Text
		t.Plain = nameTok.Demoted
		if p.peek().Kind == token.KindColonColon {
			p.advance()
			qual := p.peek()
			if isTypeNameToken(qual) {
				p.advance()
				t.PackageQualifier = nameTok.Text
				t.Name = qual.Text
			}
			// Types nest: "C::D::t" (IEEE 1800-2023 A.2.2.1).
			for t.PackageQualifier != "" && p.peek().Kind == token.KindColonColon && p.peekAt(1).Kind == token.KindIdent {
				p.advance()
				t.PackageQualifier += "::" + t.Name
				t.Name = p.advance().Text
			}
		}
	}

	if s, u := p.consumeSignedUnsigned(); s || u {
		t.Signed, t.Unsigned = s, u
		if next := p.peek(); next.Text == "signed" || next.Text == "unsigned" {
			p.errorf(next, "6.11.3", "a type has one signing, found %q", next.Text)
			p.advance()
		}
	}
	return t
}

func isTypeNameToken(tok preprocessor.Token) bool {
	return tok.Kind == token.KindIdent || tok.Kind == token.KindKeyword
}

func (p *parser) consumeSignedUnsigned() (signed, unsigned bool) {
	switch p.peek().Text {
	case "signed":
		p.advance()
		return true, false
	case "unsigned":
		p.advance()
		return false, true
	}
	return false, false
}

// parseDims consumes zero or more array/bit-range dimensions: [expr] or
// [expr:expr], repeated. Used for both a type's packed dimensions and a
// declarator's unpacked dimensions -- identical bracket syntax either
// way.
func (p *parser) parseDims() []ast.Dim {
	var dims []ast.Dim
	for p.peek().Kind == token.KindLBrack {
		p.advance() // '['
		left := p.collectRangeBound()
		var right []preprocessor.Token
		incomplete := false
		if p.peek().Kind == token.KindColon {
			if len(left) == 0 {
				p.errorf(p.peek(), "7.4", "expected an expression before ':'")
				incomplete = true
			}
			colon := p.advance()
			right = p.collectUntil(token.KindRBrack)
			if len(right) == 0 {
				p.errorf(colon, "7.4", "expected an expression after ':'")
				incomplete = true
			}
		}
		if p.peek().Kind == token.KindRBrack {
			// closeUnbalanced stands one in for a ']' that is missing.
			incomplete = incomplete || added(p.peek())
			p.advance()
		} else {
			incomplete = true
		}
		dims = append(dims, ast.Dim{LeftExpr: deferSpan(left), RightExpr: deferSpan(right), Incomplete: incomplete})
	}
	return dims
}

// collectRangeBound collects a dimension's left bound, up to the ':' or ']'
// that ends it. A ':' answering a '?' belongs to the conditional (LRM
// 11.4.11): "[c ? 0 : n-1 : 0]" has the left bound "c ? 0 : n-1".
func (p *parser) collectRangeBound() []preprocessor.Token {
	var out []preprocessor.Token
	pending := 0 // '?' still waiting for their ':'
	for {
		out = append(out, p.collectUntil(token.KindColon, token.KindRBrack, token.KindQuest)...)
		switch k := p.peek().Kind; {
		case k == token.KindQuest:
			pending++
		case k == token.KindColon && pending > 0:
			pending--
		default:
			return out
		}
		out = append(out, p.peek())
		p.advance()
	}
}

// collectUntil consumes and returns tokens up to (not including) the
// first one matching any of stopKinds at bracket/paren/brace depth zero,
// or until end of input. Depth-aware so a nested call or index inside an
// expression (e.g. the $clog2(WIDTH) in "[$clog2(WIDTH)-1:0]") doesn't
// trip the stop condition early.
func (p *parser) collectUntil(stopKinds ...token.Kind) []preprocessor.Token {
	depth := 0
	var out []preprocessor.Token
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			return out
		}
		if depth == 0 {
			for _, k := range stopKinds {
				if tok.Kind == k {
					return out
				}
			}
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		}
		out = append(out, tok)
		p.advance()
	}
}

// collectTypeDefault collects the data type a type parameter is given (LRM
// 6.20.3), up to its ',' or ';'. The type may itself be a keyword, so unlike
// collectExprUntil only a keyword or a name on a later line is taken for the
// next item, the ';' being missing.
func (p *parser) collectTypeDefault(stopKinds ...token.Kind) []preprocessor.Token {
	depth := 0
	var out []preprocessor.Token
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			return out
		}
		if depth == 0 {
			if slices.Contains(stopKinds, tok.Kind) {
				return out
			}
			if len(out) > 0 && p.startsItemAfterType() {
				return out
			}
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		}
		out = append(out, tok)
		p.advance()
	}
}

// startsItemAfterType reports whether the token under the cursor, in or just
// after a data type, begins the next item. A type may go on across lines:
// "virtual" to "interface", "enum" to its base type, a type to its signing.
func (p *parser) startsItemAfterType() bool {
	tok, prev := p.peek(), p.toks[p.pos-1]
	if onSameLine(prev, tok) || prev.Text == "virtual" || prev.Text == "enum" || tok.Text == "signed" || tok.Text == "unsigned" {
		return false
	}
	if tok.Kind == token.KindKeyword {
		return isDeclBoundaryKeyword(tok.Text) && !isTypeCastKeyword(tok, p.peekAt(1))
	}
	// A built-in type ends in its keyword, a dimension or a signing.
	builtin := prev.Kind == token.KindKeyword && (dataTypeKeywords[prev.Text] || prev.Text == "signed" || prev.Text == "unsigned")
	return builtin && namedItemShape(p.toks, p.pos) || startsNamedItem(p.toks, p.pos)
}

// requireValue reports an "=" that nothing follows.
func (p *parser) requireValue(eq preprocessor.Token, value []preprocessor.Token) {
	if len(value) == 0 {
		p.errorf(eq, "6.8", "expected an expression after '='")
	}
}

// collectExprUntil is collectUntil, generalized with awareness of
// isDeclBoundaryKeyword -- used only where the tokens being collected are
// a specific declaration's own trailing content (a parameter or localparam's
// default value expression, see parseParameterDecl, and a port's default,
// see ports.go) rather than a bracket-bounded group like
// collectUntil's other callers (ExtendsArgs in classes.go, a dimension's
// range here in types.go -- all bounded by a bracket the
// SAME construct just opened, a structurally different and lower-risk
// situation: nothing downstream of that bracket has a plausible read as
// the start of an unrelated declaration). If the terminator collectUntil
// is looking for (comma/';') is missing, it has no way to notice and just
// keeps collecting straight through the next declaration's own tokens,
// silently stealing them; collectExprUntil instead also stops (without
// consuming) at a keyword that plausibly starts a new declaration at
// depth zero, so the caller's own existing "did I actually find my
// terminator" check fires and reports the missing ';' instead of the
// theft going unnoticed. A builtin type keyword immediately followed by
// "'" is excluded (isTypeCastKeyword) -- "int'(x)"-style casts (LRM
// 6.24.1) are ordinary, legal content of a default value expression, not
// a sign the next declaration has begun.
func (p *parser) collectExprUntil(stopKinds ...token.Kind) []preprocessor.Token {
	depth := 0
	var out []preprocessor.Token
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			return out
		}
		if depth == 0 {
			for _, k := range stopKinds {
				if tok.Kind == k {
					return out
				}
			}
			if tok.Kind == token.KindKeyword && isDeclBoundaryKeyword(tok.Text) && !isTypeCastKeyword(tok, p.peekAt(1)) {
				return out
			}
			if len(out) > 0 && startsNamedItem(p.toks, p.pos) {
				return out
			}
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		}
		out = append(out, tok)
		p.advance()
	}
}

// splitDeclaratorsToSemi is splitByComma(Semi) with the same
// isDeclBoundaryKeyword awareness collectExprUntil has, for the callers
// whose list is terminated by the declaration's own ';' rather than by a
// bracket the same construct just opened -- a variable/net declaration, a
// virtual interface handle, the declarator half of the
// variable-vs-instantiation split, and a struct/union member.
//
// Without it, a declaration missing its ';' scans straight through the
// NEXT declaration's tokens and swallows them into its own last group:
// "logic" alone on a line above "module top;" consumed "module top ;",
// failed to parse it as a declarator, and deleted the module from the
// result entirely. Stopping (unconsumed) at a decl-boundary keyword makes
// the caller's existing "did I actually find my terminator" check fire and
// report the missing ';' instead, leaving the next declaration for
// parseBody to dispatch on normally. A builtin type keyword immediately
// followed by "'" is exempt (isTypeCastKeyword), same as in
// collectExprUntil: an "int'(x)" cast is ordinary content of an
// initializer, not the next declaration starting.
func (p *parser) splitDeclaratorsToSemi() (groups [][]preprocessor.Token, closed bool) {
	return p.splitByComma(token.KindSemi, true)
}

func (p *parser) splitByComma(stopKind token.Kind, stopAtDeclBoundary bool) (groups [][]preprocessor.Token, closed bool) {
	depth := 0
	var current []preprocessor.Token
	flush := func() { groups = append(groups, current); current = nil }
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			flush()
			return groups, false
		}
		if depth == 0 && tok.Kind == stopKind {
			flush()
			p.advance()
			return groups, true
		}
		if stopAtDeclBoundary && depth == 0 && tok.Kind == token.KindKeyword &&
			isDeclBoundaryKeyword(tok.Text) && !isTypeCastKeyword(tok, p.peekAt(1)) {
			flush()
			return groups, false
		}
		if stopAtDeclBoundary && depth == 0 && len(current) > 0 && startsNamedItem(p.toks, p.pos) {
			flush()
			return groups, false
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		case token.KindComma:
			if depth == 0 {
				flush()
				p.advance()
				continue
			}
		}
		current = append(current, tok)
		p.advance()
	}
}

// newSubParser returns a parser scoped to toks alone, sharing nothing
// with p -- used to parse an already-comma-isolated group from
// preprocessor.SplitBalancedArgs (a single port, parameter override, or
// port connection) without that group's own bounds/EOF handling
// interacting with the outer token stream. Its errors accumulate
// separately and must be merged back via mergeErrors.
// newSubParser builds a parser over one already-comma-isolated group,
// carrying the parent's current position as a fallback for eofToken.
//
// That fallback is what keeps an EMPTY group attributable. A stray comma
// ("module top(input logic clk, , output logic rst);") produces a group
// with no tokens at all, and a sub-parser over it has nothing of its own
// to point an error at -- without the fallback "expected an identifier"
// would be recorded at File "" line 0 character 0, landing a diagnostic on
// line 1 of no file. In a multi-file session with include attribution that is
// unattributable noise.
func (p *parser) newSubParser(toks []preprocessor.Token) *parser {
	return &parser{toks: toks, fallback: p.peek(), expansions: p.expansions}
}

func (p *parser) mergeErrors(sub *parser) {
	p.errs = append(p.errs, sub.errs...)
	p.suppressed = append(p.suppressed, sub.suppressed...)
}

// allErrors is every error a finished sub-parser holds. Both lists matter: what
// it read through sub-parsers of its own is only in the second.
func (p *parser) allErrors() []Error {
	return append(slices.Clip(p.errs), p.suppressed...)
}

// remainingTokens returns every token left in p (from the cursor to the
// end) and advances the cursor to the end. Meant for a sub-parser scoped
// to one isolated group (see newSubParser): once a fixed prefix like
// "= " has been consumed, whatever's left in the group is unambiguously
// a raw expression span with no further delimiter to look for.
func (p *parser) remainingTokens() []preprocessor.Token {
	rest := p.toks[p.pos:]
	p.pos = len(p.toks)
	return rest
}
