package parser

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// externMethodQualifierKeywords are the method qualifiers that can appear
// between "extern" and "function"/"task" in an out-of-class-body method
// prototype (LRM 8.24), e.g. "extern virtual function void f();". None is
// tracked on ast.Function/Task, matching how "virtual"/"static" are
// consumed-but-untracked everywhere else this parser sees them.
var externMethodQualifierKeywords = map[string]bool{
	"virtual": true, "static": true, "protected": true, "local": true, "pure": true,
}

// gatePrimitiveKeywords are the built-in gate/switch primitive names (LRM
// 28.3, 28.4, 28.6, 28.12) that can start a primitive instantiation at
// module scope ("and g1 (y, a, b);") -- structurally similar to a module
// instantiation, but modeled as an ast.GateInstantiation (parseGateInstantiation)
// rather than an Instance: a gate has no declaration of its own to resolve
// against (there's no "module and" anywhere to jump to).
var gatePrimitiveKeywords = map[string]bool{
	"and": true, "nand": true, "or": true, "nor": true, "xor": true, "xnor": true,
	"buf": true, "not": true, "bufif0": true, "bufif1": true, "notif0": true, "notif1": true,
	"nmos": true, "pmos": true, "cmos": true, "rnmos": true, "rpmos": true, "rcmos": true,
	"tran": true, "tranif0": true, "tranif1": true, "rtran": true, "rtranif0": true, "rtranif1": true,
	"pullup": true, "pulldown": true,
}

// memberQualifierKeywords are the class-member/variable qualifiers this
// parser recognizes in a leading run, in any order or combination --
// real-world SV code writes these in every order ("protected virtual
// function", "virtual protected function", "static local task", "local
// static int x;", ...), which parseDecl's original shape (one case per
// keyword, each checking only ONE fixed following token) couldn't
// accommodate: a qualifier appearing in an unexpected slot either
// corrupted the parse (parseTypeBase happily consumes a stray qualifier
// keyword AS a type name -- isTypeNameToken accepts any keyword) or
// silently dropped a flag. See parseQualifiedDecl.
//
// "pure"/"extern" are deliberately NOT included here -- they keep their
// own existing, already order-tolerant dispatch (see the "extern" case's
// own qualifier scan, and "pure"'s own case), and folding them into this
// generic path would incorrectly imply e.g. "extern int x;" is a real
// declaration shape.
var memberQualifierKeywords = map[string]bool{
	"virtual": true, "static": true, "local": true, "protected": true,
	"rand": true, "randc": true, "const": true, "var": true,
}

// concurrentAssertionKeywords are the keywords that begin a concurrent
// assertion statement (LRM 16.14): "assert"/"assume"/"cover"/"restrict"
// [property], each optionally preceded by a "block_identifier :" label.
// Used both by parseDecl's unlabeled dispatch (a plain switch case) and
// its labeled-form lookahead, which needs this as a lookup rather than a
// switch since it's checking a token two positions ahead of the label.
var concurrentAssertionKeywords = map[string]bool{
	"assert": true, "assume": true, "cover": true, "restrict": true,
}

// parseBody repeatedly dispatches on the next token via parseDecl until
// it consumes endKeyword (matched=true), hits a different recognized end
// keyword without consuming it (an implicitly unterminated body,
// tolerated the same way sigils's own scanner tolerates a stray end-
// keyword, just inverted -- missing rather than extra), or runs out of
// input. endKeyword == "" means top-level: there's no enclosing
// container, so parsing simply runs to EOF and end/matched are
// meaningless to the caller.
func (p *parser) parseBody(endKeyword string) (decls []ast.Decl, end preprocessor.Token, matched bool) {
	closing := p.closing // for the end label; the bodies within have their own
	p.closing = ""
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			if endKeyword != "" {
				p.errorf(tok, endClause(endKeyword), "unexpected end of file, expected %s", endKeyword)
			}
			return decls, tok, false
		}
		if endKeyword != "" && tok.Kind == token.KindKeyword {
			if tok.Text == endKeyword {
				p.advance()
				p.skipEndLabel(closing)
				return decls, tok, true
			}
			if isEndKeyword(tok.Text) {
				p.errorf(tok, endClause(endKeyword), "expected %s, found %s", endKeyword, tok.Text)
				return decls, tok, false
			}
		}

		before := p.pos
		newDecls, ok := p.parseDecl()
		if ok {
			decls = append(decls, newDecls...)
		} else {
			// A sub-parser invoked from parseDecl may already have
			// recorded a more specific error (e.g. expectIdent's
			// "expected an identifier"); this generic one is added
			// unconditionally anyway rather than trying to distinguish
			// that case from "nothing matched at all" -- occasionally
			// double-reporting one syntax problem is a minor cosmetic
			// cost, worth it for guaranteeing every recovery has some
			// recorded error rather than silently skipping.
			p.errorf(tok, "A.1", "unexpected token %q, skipping to the next declaration", tok.Text)
			// recover() only applies when parseDecl honored its "ok=false
			// means the cursor didn't move" contract. A parse function that
			// consumed part (or all) of a malformed declaration before
			// giving up has made forward progress, and the cursor
			// sits at whatever follows -- very often the NEXT
			// declaration's first token. recover() unconditionally consumes
			// the token it starts on and then skips to the following ';',
			// so running it there deletes that next declaration outright
			// (a half-typed "logic" above a module would take the whole
			// module with it). Skipping recover() can't spin the loop:
			// either the cursor moved here, or recover() runs and consumes
			// at least one token.
			if p.pos == before {
				p.recover()
			}
		}
	}
}

// parseDecl attempts to parse one declaration starting at the cursor,
// dispatching on the current token, and returns every ast.Decl it
// produced -- almost always one, but a multi-name variable or parameter
// declaration ("logic a, b, c;") produces several from a single
// statement, which is why this returns a slice rather than one Decl.
// Returns ok=false (consuming nothing) if nothing recognized starts
// here -- parseBody's caller handles that via recover.
func (p *parser) parseDecl() ([]ast.Decl, bool) {
	p.skipAttributeInstances()

	tok := p.peek()
	if tok.Kind == token.KindSemi {
		// A lone top-level ';' -- most often trailing a closing keyword
		// that doesn't itself take one ("endmodule;", "end;"), which isn't
		// legal SV but is harmless enough that tools commonly tolerate it
		// as a no-op empty declaration rather than erroring; either way,
		// silently accepting it here is cheaper and no less correct than
		// reporting a spurious error over stray punctuation with no
		// information content.
		p.advance()
		return nil, true
	}
	if tok.Kind == token.KindIdent && p.peekAt(1).Kind == token.KindColon && concurrentAssertionKeywords[p.peekAt(2).Text] {
		// "a1: assert property (...);" -- a block-identifier-labeled
		// concurrent assertion statement (LRM 16.14), which would
		// otherwise reach parseVariableOrInstantiation and misparse as a
		// malformed variable/instantiation starting with "a1" (the ':'
		// isn't a name/dims/paren, so it fails there instead). A bare
		// "Ident Colon" has no other legal meaning at this dispatch level
		// -- everything else that could produce one (a case-statement
		// label, a ternary expression) only occurs inside a procedural
		// body or case item, which this dispatch does not reach -- so this
		// check is narrow enough to only ever fire here.
		return p.parseAssertionItem()
	}
	if tok.Kind == token.KindIdent && p.peekAt(1).Kind == token.KindDot && p.peekAt(2).Kind == token.KindIdent &&
		p.peekAt(3).Kind == token.KindIdent {
		return p.parseInterfacePortDecl()
	}
	if tok.Kind == token.KindIdent {
		return p.parseVariableOrInstantiation()
	}
	if tok.Kind == token.KindSystemIdent && tok.Text == "$unit" && p.peekAt(1).Kind == token.KindColonColon {
		return p.parseVariableOrInstantiation()
	}
	if tok.Kind == token.KindSystemIdent && elabTaskNames[tok.Text] {
		return oneDecl(p.parseElabTask(), true)
	}
	if tok.Kind != token.KindKeyword {
		return nil, false
	}
	switch tok.Text {
	case "module", "macromodule":
		return oneDecl(p.parseContainer(ast.KindModule, "endmodule"))
	case "program":
		if p.peekAt(1).Kind == token.KindSemi {
			return p.parseAnonymousProgram()
		}
		return oneDecl(p.parseContainer(ast.KindProgram, "endprogram"))
	case "interface":
		if p.peekAt(1).Text == "class" {
			return oneDecl(p.parseClass())
		}
		return oneDecl(p.parseContainer(ast.KindInterface, "endinterface"))
	case "class":
		return oneDecl(p.parseClass())
	case "virtual", "static", "rand", "randc", "const", "var", "local", "protected":
		// A class member or module-scope variable introduced by one or
		// more of these qualifiers, in any order -- see parseQualifiedDecl
		// and memberQualifierKeywords for why this is a single unified
		// lookahead rather than one case per keyword (each of which would
		// check only ONE fixed following token, so a qualifier
		// combination in an unexpected order would corrupt the parse or
		// silently drop a flag).
		return p.parseQualifiedDecl()
	case "pure":
		// "pure constraint name;" (LRM 18.5.2, an abstract class's
		// constraint prototype) -- checked first since it has no "virtual"
		// in it at all, unlike "pure virtual function/task ...;" below.
		if p.peekAt(1).Text == "constraint" {
			p.advance() // "pure"
			return oneDecl(markPure(p.parseConstraintPrototype()))
		}
		return p.parsePureVirtual(map[string]bool{})
	case "package":
		return oneDecl(p.parsePackage())
	case "typedef":
		return oneDecl(p.parseTypedef())
	case "parameter", "localparam", "specparam":
		return p.parseParameterDecl()
	case "nettype":
		return oneDecl(p.parseNettype())
	case "input", "output", "inout", "ref":
		// A non-ANSI port declaration (LRM 23.2.2.3, A.2.1.2), giving
		// direction/type to a name the container's header port list already
		// declared bare -- see parsePortDecl and parseContainer's merge pass.
		return p.parseContainerPortDecl()
	case "function":
		return oneDecl(p.parseFunction(false))
	case "task":
		return oneDecl(p.parseTask(false))
	case "extern":
		// "extern function/task ..." (LRM 8.24) or "extern constraint
		// name;" (LRM 18.5.1), optionally preceded by one or more method
		// qualifiers ("extern virtual function ...", "extern static task
		// ...", ...) -- looked ahead without consuming first, so a
		// malformed "extern" followed by neither a qualifier nor function/
		// task/constraint still consumes nothing, matching this function's
		// "ok=false means the cursor didn't move" contract.
		switch p.peekAt(1).Text {
		case "module", "macromodule", "interface", "program", "primitive":
			return oneDecl(p.parseExternContainer())
		case "forkjoin":
			if p.peekAt(2).Text != "task" {
				return nil, false
			}
			p.advance() // "extern"
			p.advance() // "forkjoin"
			d, ok := p.parseTask(true)
			if t, isTask := d.(*ast.Task); isTask {
				t.ForkJoin = true
			}
			return oneDecl(d, ok)
		}
		lookahead := 1
		for externMethodQualifierKeywords[p.peekAt(lookahead).Text] {
			lookahead++
		}
		switch p.peekAt(lookahead).Text {
		case "function":
			p.advance() // "extern"
			quals := map[string]bool{}
			for externMethodQualifierKeywords[p.peek().Text] {
				quals[p.advance().Text] = true
			}
			return markMethod(quals)(p.parseFunction(true))
		case "task":
			p.advance() // "extern"
			quals := map[string]bool{}
			for externMethodQualifierKeywords[p.peek().Text] {
				quals[p.advance().Text] = true
			}
			return markMethod(quals)(p.parseTask(true))
		case "constraint":
			p.advance() // "extern"
			for externMethodQualifierKeywords[p.peek().Text] {
				p.advance()
			}
			d, ok := p.parseConstraintPrototype()
			if c, isC := d.(*ast.Constraint); isC {
				c.Extern = true
			}
			return oneDecl(d, ok)
		}
		return nil, false
	case "import":
		if p.peekAt(1).Kind == token.KindStringLiteral {
			return oneDecl(p.parseDPIImport())
		}
		return p.parseImport()
	case "initial", "always", "always_comb", "always_ff", "always_latch", "final", "assign":
		// A procedural block, or a continuous assignment ("assign a = b;",
		// LRM 10.3 -- grammatically a statement too, not a procedural
		// block, but the same "one semicolon-terminated statement"
		// shape skipProceduralConstruct handles), at container scope.
		// parseProceduralItem takes the extent from
		// skipProceduralConstruct and parses the tokens in it as
		// statements. Taking the extent first, rather than falling through
		// to the generic unrecognized-token recovery, keeps that recovery
		// from cascading into several spurious errors for one ordinary,
		// extremely common construct (every statement inside an
		// "initial begin ... end" otherwise looks like its own bad
		// top-level declaration once recover() -- which doesn't
		// understand begin/end nesting -- stops at the first semicolon it
		// finds).
		return []ast.Decl{p.parseProceduralItem()}, true
	case "assert", "assume", "cover", "restrict":
		return p.parseAssertionItem()
	case "primitive":
		return oneDecl(p.parseUDP())
	case "constraint":
		return oneDecl(p.parseConstraint())
	case "covergroup":
		return oneDecl(p.parseCovergroup())
	case "property":
		return oneDecl(p.parsePropertyDecl())
	case "sequence":
		return oneDecl(p.parseSequenceDecl())
	case "clocking":
		return oneDecl(p.parseClocking(p.pos, false, false))
	case "default":
		// Module-level "default clocking" / "default disable iff" (LRM 14.12,
		// 16.15); a bare "default:" label never reaches this dispatch.
		return p.parseDefaultItem()
	case "checker":
		return oneDecl(p.parseChecker())
	case "specify":
		return p.parseSpecify()
	case "defparam":
		return p.parseDefparam()
	case "modport":
		return p.parseModportDecl()
	case "bind":
		return p.parseBind()
	case "timeunit", "timeprecision":
		return p.parseTimeUnit()
	case "export":
		return p.parseExport()
	case "let":
		return p.parseLet()
	case "alias":
		return p.parseAlias()
	case "config":
		return oneDecl(p.parseConfig())
	case "global":
		// "global clocking [name] @(...); ... endclocking" (LRM 14.14) --
		// only recognized in this specific "global clocking" shape (unlike
		// "clocking" above, "global" has other legitimate uses this
		// dispatch never reaches -- e.g. inside a procedural body or
		// generate construct -- so it's deliberately not treated as a
		// standalone recognized keyword the way "clocking" itself is).
		if p.peekAt(1).Text != "clocking" {
			return nil, false
		}
		start := p.pos
		p.advance() // "global"
		return oneDecl(p.parseClocking(start, false, true))
	case "generate":
		return p.parseGenerateRegion()
	case "endgenerate", "end":
		// The construct that owns a closer consumes it, so this one has no
		// opener.
		p.errorf(tok, endClause(tok.Text), "%q closes nothing", tok.Text)
		p.advance()
		p.skipEndLabel("")
		return nil, true
	case "begin":
		// A bare generate block at item scope (LRM 27.3).
		n := p.parseGenerateBlock("")
		return []ast.Decl{n}, true
	case "else":
		// parseGenerateIf consumes the "else" of its "if".
		p.errorf(tok, "27.5", "\"else\" without an \"if\"")
		p.advance()
		return nil, true
	case "if":
		return p.parseGenerateIf()
	case "for":
		return p.parseGenerateFor()
	case "case":
		return p.parseGenerateCase()
	}
	if gatePrimitiveKeywords[tok.Text] {
		return p.parseGateInstantiation()
	}
	if isVariableStartKeyword(tok.Text) || isTypeRefStart(tok, p.peekAt(1)) {
		decls, ok := p.parseVariableDecl()
		markNoVar(decls)
		return decls, ok
	}
	return nil, false
}

// markNoVar records the variables among decls that a type reference declares,
// for declarations written without "var".
func markNoVar(decls []ast.Decl) {
	for _, d := range decls {
		if v, ok := d.(*ast.Variable); ok && v.Type.TypeRef != nil {
			v.TypeRefWithoutVar = true
		}
	}
}

// isTypeRefStart reports whether tok and next open a type reference,
// "type(expr)" (LRM 6.23), which is a data_type (A.2.2.1) and so can begin
// a data declaration: "type(P) debug_P = P;".
func isTypeRefStart(tok, next preprocessor.Token) bool {
	return tok.Kind == token.KindKeyword && tok.Text == "type" && next.Kind == token.KindLParen
}

// parseQualifiedDecl parses a class member or module-scope variable
// introduced by one or more of memberQualifierKeywords, in any order: a
// method ("[quals] function/task ..."), a constraint ("[quals] constraint
// name { ... }"), a virtual interface handle ("[quals] virtual
// [interface] Name[.modport] name;" -- see parseVirtualInterfaceDecl), or
// an ordinary (possibly rand/randc/static-qualified) variable/net
// declaration. The cursor is expected to be at the first qualifier
// keyword -- parseDecl's dispatch already confirmed that.
// onlyClassItemQualifiers reports whether every qualifier in quals is one a
// pure virtual method's prototype may carry.
func onlyClassItemQualifiers(quals map[string]bool) bool {
	for q := range quals {
		if !classItemQualifiers[q] {
			return false
		}
	}
	return len(quals) > 0
}

func (p *parser) parseQualifiedDecl() ([]ast.Decl, bool) {
	// "virtual class"/"virtual interface class" (a class DECLARATION, not
	// a class MEMBER) only ever starts with "virtual" as the very first
	// token -- a class declaration takes no qualifier prefix of its own.
	// Checked unconditionally before the qualifier-run scan below, same
	// as this parser's original "virtual" case did.
	if p.peek().Text == "virtual" &&
		(p.peekAt(1).Text == "class" || (p.peekAt(1).Text == "interface" && p.peekAt(2).Text == "class")) {
		return oneDecl(p.parseClass())
	}

	quals := make(map[string]bool)
	n := 0
	// A lifetime may follow "const" and "var" ("var automatic int x"; LRM
	// A.2.1.3).
	for memberQualifierKeywords[p.peekAt(n).Text] || p.peekAt(n).Text == "automatic" && (quals["var"] || quals["const"]) {
		if t := p.peekAt(n); quals[t.Text] {
			p.errorf(t, "A.2.1", "%q is written twice", t.Text)
		}
		quals[p.peekAt(n).Text] = true
		n++
	}
	next := p.peekAt(n)
	if quals["virtual"] && quals["static"] && (next.Text == "function" || next.Text == "task") {
		p.errorf(p.peek(), "8.10", "a static method cannot be virtual")
	}
	if quals["local"] && quals["protected"] {
		p.errorf(p.peek(), "8.18", "a member cannot be both local and protected")
	}

	// "protected pure virtual function f();": the BNF puts "pure virtual"
	// first (LRM A.1.9: pure virtual { class_item_qualifier }
	// method_prototype), but slang and simulators take the qualifiers on
	// either side. Reported once, and parsed as the prototype it is, so the
	// rest of the class is not disturbed.
	if p.pureVirtualAt(n) && onlyClassItemQualifiers(quals) {
		first := p.peek()
		p.errorf(first, "A.1.9", "%q is written before \"pure virtual\", which comes first in a pure virtual method's prototype", first.Text)
		for range n {
			p.advance()
		}
		return p.parsePureVirtual(quals)
	}

	switch next.Text {
	case "function":
		for range n {
			p.advance() // qualifiers: virtual, static, local and protected are kept
		}
		return markMethod(quals)(p.parseFunction(false))
	case "task":
		for range n {
			p.advance()
		}
		return markMethod(quals)(p.parseTask(false))
	case "constraint":
		for range n {
			p.advance()
		}
		return oneDecl(p.parseConstraint())
	case "typedef":
		// "local typedef ..." / "protected typedef ..." in a class: a
		// property_qualifier before a data_declaration (LRM A.1.9). Only
		// those two mean anything for a type (LRM 8.18).
		for i := range n {
			if q := p.peekAt(i); q.Text != "local" && q.Text != "protected" {
				p.errorf(q, "8.18", "a typedef cannot be %s", q.Text)
			}
		}
		for range n {
			p.advance()
		}
		d, ok := p.parseTypedef()
		if td, isTD := d.(*ast.Typedef); isTD {
			td.Access = access(quals)
		}
		return oneDecl(d, ok)
	}

	if quals["virtual"] {
		// A virtual interface handle, possibly preceded by other
		// qualifiers ("protected virtual my_if vif;"). Consume everything
		// up to (not including) "virtual" itself -- parseVirtualInterfaceDecl
		// expects to start there, same as when it's reached directly with
		// no leading qualifiers. A qualifier written AFTER "virtual"
		// (e.g. "virtual protected my_if vif;") isn't specially supported.
		for p.peek().Text != "virtual" {
			p.advance()
		}
		if p.peekAt(1).Kind != token.KindIdent && (p.peekAt(1).Text != "interface" || p.peekAt(2).Kind != token.KindIdent) {
			return nil, false
		}
		decls, ok := p.parseVirtualInterfaceDecl()
		for _, d := range decls {
			if v, isVar := d.(*ast.Variable); isVar {
				v.IsStatic = quals["static"] // one for all objects (LRM 8.9)
			}
		}
		return decls, ok
	}

	for range n {
		p.advance()
	}
	// "var c;", "var e = 0;": var with an implicit data type (LRM 6.8,
	// data_type_or_implicit), so the name after it is the declared name,
	// not a type, unless a second name follows ("var my_t x;").
	implicit := quals["var"] && p.peek().Kind == token.KindIdent && !p.looksLikeTypedDeclaration()
	// "var signed b;": likewise, with only the signing written.
	if s := p.peek().Text; quals["var"] && (s == "signed" || s == "unsigned") && p.peekAt(1).Kind == token.KindIdent {
		implicit = true
	}
	if s := p.peek(); !quals["var"] && s.Kind == token.KindKeyword && (s.Text == "signed" || s.Text == "unsigned") {
		p.errorf(s, "6.8", "a declaration needs a type or \"var\" before %q", s.Text)
	}
	decls, ok := p.parseVariableDeclQualified(quals["rand"], quals["randc"], quals["static"], implicit)
	if !quals["var"] {
		markNoVar(decls)
	}
	if a := access(quals); a != "" || quals["automatic"] || quals["const"] {
		for _, d := range decls {
			if v, isVar := d.(*ast.Variable); isVar {
				v.Access = a
				v.Automatic = quals["automatic"]
				v.Const = quals["const"]
			}
		}
	}
	return decls, ok
}

// oneDecl adapts a single-Decl parse function's result to parseDecl's
// slice-returning contract.
func oneDecl(d ast.Decl, ok bool) ([]ast.Decl, bool) {
	if !ok {
		return nil, false
	}
	return []ast.Decl{d}, true
}

// skipAttributeInstances consumes zero or more "(* name [= value], ... *)"
// attribute instance groups (LRM 5.12) preceding a declaration. Attributes
// are synthesis/tool metadata that the AST does not keep: each group's shape
// ("name [= value], ...") is checked and its values are parsed so that errors
// in them are reported, then the group is dropped so the declaration that
// follows is unaffected. The lexer already tokenizes "(*"/"*)" as
// their own fixed KindAttrOpen/KindAttrClose kinds (never confused with a
// regular '(' / ')', e.g. in an attribute value like "attr = foo(bar)"),
// so finding the matching close is just a scan to the next KindAttrClose,
// no depth tracking needed.
func (p *parser) skipAttributeInstances() {
	for p.peek().Kind == token.KindAttrOpen {
		open := p.advance() // "(*"
		from := p.pos
		for p.peek().Kind != token.KindAttrClose && p.peek().Kind != token.KindEOF {
			p.advance()
		}
		if p.peek().Kind == token.KindAttrClose {
			if !attributeList(p.toks[from:p.pos]) {
				p.errorf(open, "5.12", "expected \"name [= value]\" in an attribute")
			} else {
				for _, part := range splitTop(p.toks[from:p.pos], token.KindComma) {
					if len(part) > 2 {
						parseSpan(part[2:], false, &p.suppressed) // reports a value that does not parse
					}
				}
			}
			p.advance() // "*)"
		}
	}
}

// skipEndLabel consumes the optional ": name" after a closing keyword
// ("endmodule : top"), which must repeat the name of what it closes (LRM
// 9.3.4, and the same for each declaration). name is "" where it isn't known.
func (p *parser) skipEndLabel(name string) {
	if p.peek().Kind != token.KindColon {
		return
	}
	// The rule on an end label is that of the construct it closes.
	clause := "9.3.4"
	if end := p.toks[max(p.pos-1, 0)].Text; end != "end" && strings.HasPrefix(end, "end") {
		clause = endClause(end)
	}
	p.advance() // ":"
	// "new" is a keyword, but is also the name of a class constructor.
	next := p.peek()
	if next.Kind != token.KindIdent && !(next.Kind == token.KindKeyword && next.Text == "new") {
		p.errorf(next, clause, "expected a name after ':', found %s", describeTok(next))
		return
	}
	p.advance()
	if name != "" && !ident.Same(next.Text, name) {
		p.errorf(next, clause, "end label %q does not match %q", next.Text, name)
	}
}

func (p *parser) parseContainer(kind ast.ContainerKind, endKeyword string) (ast.Decl, bool) {
	nettype, drive := p.peek().Nettype.String(), p.peek().Drive.String()
	p.advance() // "module"/"macromodule"/"interface"/"program"
	lifetime := ""
	if p.peek().Text == "automatic" || p.peek().Text == "static" {
		lifetime = p.advance().Text // LRM 23.2.1, 24.3, 25.3
	}
	nameTok, ok := p.expectIdent("23.2.1")
	if !ok {
		return nil, false
	}
	c := &ast.Container{ContainerKind: kind, Name: nameTok.Text, DefaultNettype: nettype, UnconnectedDrive: drive, Lifetime: lifetime}
	c.Position = p.namePosition(nameTok)

	// A "package_import_declaration" (LRM 26.3) may appear directly in a
	// module/interface/program header, before the parameter/port lists
	// ("module m import my_pkg::*; (...);") -- distinct from an ordinary
	// body-level import, which parseBody/parseDecl already handles once
	// the body starts below. Not consuming these here left parsePortList
	// looking at "import" (which it doesn't recognize at all) instead of
	// '(', dropping the entire port list and misparsing the header.
	var headerImports []ast.Decl
	for p.peek().Text == "import" {
		imports, ok := p.parseImport()
		if !ok {
			break
		}
		headerImports = append(headerImports, imports...)
	}
	p.importNeedsList(len(headerImports) > 0)

	c.HasParamList = p.peek().Kind == token.KindHash
	c.Params = p.parseParamPortList()
	if p.peek().Kind == token.KindLParen && p.peekAt(1).Kind == token.KindDotStar && p.peekAt(2).Kind == token.KindRParen {
		p.advance()
		p.advance()
		p.advance()
		c.WildcardPorts = true
	} else {
		c.Ports, c.NullPorts = p.parseHeaderPorts()
	}
	p.endHeader("23.2.1")

	p.closing = c.Name
	body, end, _ := p.parseBody(endKeyword)
	c.Body = append(headerImports, body...)
	if !c.WildcardPorts {
		// With "(.*)" the ports come from the extern declaration, and the body
		// may declare them as in the non-ANSI style (LRM 23.5), so there is no
		// header list to attach them to.
		c.Body = p.mergeNonANSIPortDecls(c.Ports, c.Body)
	}
	if kind != ast.KindInterface {
		p.rejectItems(c.Body, "25.5", "a modport belongs in an interface", func(d ast.Decl) bool { _, ok := d.(*ast.Modport); return ok })
	}
	c.EndLine, c.EndCharacter = end.Line, end.Character
	return c, true
}

// attachInterfacePort gives the header port named like v the type of v, and
// reports whether it did. "counter_if.mp c;" and "counter_if c;" in a non-ANSI
// module body declare an interface port (LRM 23.2.2.3, A.2.1.2), which has no
// direction: so only a port still without one, and a user type name, match.
func (p *parser) attachInterfacePort(ports []ast.Port, byName *portIndex, v *ast.Variable) bool {
	if v.Type.Name == "" || token.Keywords[v.Type.Name] || v.NetType != "" || v.InitialExpr != nil {
		return false
	}
	for _, i := range byName.named(v.Name) {
		if ident.Same(ports[i].Name, v.Name) && ports[i].FromBody && ports[i].Direction == ast.DirUnspecified && ports[i].Type.Name != "" {
			p.errorf(preprocessor.Token{Token: token.Token{Line: v.Line, Character: v.Character}, File: v.Position.File},
				"23.2.2", "port %q is declared twice", v.Name)
			return true
		}
		if ident.Same(ports[i].Name, v.Name) && !ports[i].Explicit && ports[i].Ref == nil && !declaresPort(ports[i]) && !ports[i].FromBody {
			ports[i].Type = v.Type
			ports[i].UnpackedDims = v.UnpackedDims
			ports[i].FromBody = true
			return true
		}
	}
	return false
}

// portIndex finds the header ports of a name, in order (see
// mergeNonANSIPortDecls).
type portIndex struct {
	ports  []ast.Port
	byName map[string][]int
}

func (x *portIndex) named(name string) []int {
	if x.byName == nil {
		x.byName = make(map[string][]int, len(x.ports))
		for i := range x.ports {
			x.byName[ident.Canon(x.ports[i].Name)] = append(x.byName[ident.Canon(x.ports[i].Name)], i)
		}
	}
	return x.byName[ident.Canon(name)]
}

// mergeNonANSIPortDecls attaches each non-ANSI input/output/inout body
// declaration's direction and type onto the header's own Port entry of
// the same name (LRM 23.2.2.3) -- ports is c.Ports, mutated in place --
// and drops the merged *ast.PortDecl nodes from the returned body: they
// don't introduce a declared name of their own, they only supply what the
// header's bare-name entry was still missing, so nothing downstream
// (sigils' addDecl included) should see them as a second, separate
// declaration for the same port. A PortDecl naming something absent from
// ports (a typo, or one written outside a module/interface/program
// header's non-ANSI style entirely) is recorded as an error and dropped
// the same way -- there is no declared port for it to attach to.
func (p *parser) mergeNonANSIPortDecls(ports []ast.Port, body []ast.Decl) []ast.Decl {
	// What the port expressions connect to is declared in the body under its
	// own name, so those declarations stay.
	referenced := map[string][]int{}
	for i := range ports {
		if ports[i].Ref != nil {
			ast.Inspect(ports[i].Ref, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					referenced[ident.Canon(id.Name)] = append(referenced[ident.Canon(id.Name)], i)
				}
				return true
			})
		}
	}
	listed := map[string]bool{}
	for i := range ports {
		if !declaresPort(ports[i]) && !ports[i].Explicit && ports[i].Ref == nil {
			ports[i].Repeated = listed[ident.Canon(ports[i].Name)]
			listed[ident.Canon(ports[i].Name)] = true
		}
	}
	// The header ports by name, in order, made when a body declaration first
	// needs it: each looks its port up here, not through the whole list,
	// which made a netlist of many ports cost the square of their number.
	var byName portIndex
	byName.ports = ports
	declared := map[string]bool{}
	kept := make([]ast.Decl, 0, len(body))
	for _, d := range body {
		pd, ok := d.(*ast.PortDecl)
		if !ok {
			if v, isVar := d.(*ast.Variable); isVar && p.attachInterfacePort(ports, &byName, v) {
				continue
			}
			kept = append(kept, d)
			continue
		}
		matched := false
		if listed[ident.Canon(pd.Name)] {
			if declared[ident.Canon(pd.Name)] {
				p.errorf(preprocessor.Token{Token: token.Token{Line: pd.Line, Character: pd.Character}, File: pd.Position.File},
					"23.2.2", "port %q is declared twice", pd.Name)
				continue
			}
			declared[ident.Canon(pd.Name)] = true
		}
		for _, i := range byName.named(pd.Name) {
			if !ports[i].Explicit {
				ports[i].Direction = pd.Direction
				ports[i].Var = pd.Var
				ports[i].NetType = pd.NetType
				ports[i].Type = pd.Type
				ports[i].UnpackedDims = pd.UnpackedDims
				ports[i].DefaultExpr = pd.DefaultExpr
				ports[i].FromBody = true
				matched = true
			}
		}
		if used := referenced[ident.Canon(pd.Name)]; !matched && len(used) > 0 {
			for _, i := range used {
				ports[i].Direction = pd.Direction
			}
			kept = append(kept, pd)
			continue
		}
		if !matched {
			p.errorf(preprocessor.Token{Token: token.Token{Line: pd.Line, Character: pd.Character}, File: pd.Position.File},
				"23.2.2", "%q is not a port declared in the header port list", pd.Name)
		}
	}
	return kept
}

func (p *parser) parsePackage() (ast.Decl, bool) {
	p.advance() // "package"
	if p.peek().Text == "automatic" || p.peek().Text == "static" {
		p.advance() // optional lifetime qualifier (LRM 26.2) -- consumed, not tracked
	}
	nameTok, ok := p.expectIdent("26.2")
	if !ok {
		return nil, false
	}
	pkg := &ast.Package{Name: nameTok.Text}
	pkg.Position = p.namePosition(nameTok)

	p.endHeader("26.2")

	p.closing = pkg.Name
	body, end, _ := p.parseBody("endpackage")
	pkg.Body = body
	p.rejectItems(body, "26.2", "a package cannot contain a module, interface or program", func(d ast.Decl) bool { _, ok := d.(*ast.Container); return ok })
	pkg.EndLine, pkg.EndCharacter = end.Line, end.Character
	return pkg, true
}

// parseAnonymousProgram parses "program ; { item } endprogram" (LRM 24.6,
// A.1.11), the cursor on "program". It declares no scope: its items share the
// namespace of the package or compilation unit around it, so they are returned
// to be placed there, as if written without the wrapper. Only tasks,
// functions, classes and covergroups may be in one.
func (p *parser) parseAnonymousProgram() ([]ast.Decl, bool) {
	p.advance() // "program"
	p.advance() // ";"
	body, _, _ := p.parseBody("endprogram")
	p.rejectItems(body, "A.1.11", "an anonymous program holds only tasks, functions, classes and covergroups", func(d ast.Decl) bool {
		switch d.(type) {
		case *ast.Function, *ast.Task, *ast.Class, *ast.Covergroup:
			return false
		}
		return true
	})
	return body, true
}

// parseModportDecl parses "modport name (direction port [, ...])
// [, name (...)];" (LRM 25.5). A single statement can declare several
// modports at once, each becoming its own *ast.Modport -- mirrors
// parseParameterDecl's "one statement, N comma-separated results" shape,
// though unlike a parameter's shared type, each modport name here carries
// its own independent port list rather than sharing one.
func (p *parser) parseModportDecl() ([]ast.Decl, bool) {
	p.advance() // "modport"

	var decls []ast.Decl
	for {
		nameTok, ok := p.expectIdent("25.5")
		if !ok {
			p.skipHeaderToSemi()
			return decls, true
		}
		if p.peek().Kind != token.KindLParen {
			p.errorf(p.peek(), "25.5", "expected '(' after modport name %q", nameTok.Text)
			p.skipHeaderToSemi()
			return decls, true
		}
		p.advance() // '('
		// A modport's port list holds no ';' and no end keyword, so an
		// unclosed one ends there and does not take the rest of the file.
		stop := p.pos
		for stop < len(p.toks) {
			if t := p.toks[stop]; t.Kind == token.KindSemi || t.Kind == token.KindEOF || t.Kind == token.KindKeyword && isEndKeyword(t.Text) {
				break
			}
			stop++
		}
		groups, newPos, closed := preprocessor.SplitBalancedArgs(p.toks[:stop], p.pos)
		p.pos = newPos
		if !closed {
			p.errorf(p.peek(), "25.5", "unterminated modport port list")
		}

		mp := &ast.Modport{Name: nameTok.Text}
		mp.Position = p.namePosition(nameTok)
		mp.Ports, mp.Others = p.parseModportPortList(groups)
		decls = append(decls, mp)

		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance() // ',' -- another "name (...)" follows
	}

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "25.5", "expected ';' after modport declaration")
		p.skipHeaderToSemi()
	}
	return decls, true
}

// parseModportPortList parses the comma-isolated entries of one modport's
// "(...)" list (LRM 25.5). A direction, "import" or "export" covers every
// following entry until the next one: "modport m (input a, b, import f, g);".
func (p *parser) parseModportPortList(groups [][]preprocessor.Token) (ports []ast.ModportPort, others []ast.ModportItem) {
	if isEmptyGroups(groups) {
		return nil, nil
	}
	currentDir, currentKind := ast.DirUnspecified, ""
	for _, group := range groups {
		sub := p.newSubParser(group)
		sub.skipAttributeInstances()
		at := sub.peek()
		switch at.Text {
		case "import", "export":
			sub.advance()
			currentDir, currentKind = ast.DirUnspecified, at.Text
		case "clocking":
			sub.advance()
			currentDir, currentKind = ast.DirUnspecified, ""
			if name, ok := sub.expectIdent("25.5"); ok {
				item := ast.ModportItem{Kind: "clocking", Name: name.Text}
				item.Position = p.namePosition(name)
				others = append(others, item)
				sub.expectEnd("25.5", "',' or ')'")
			}
			p.suppressed = append(p.suppressed, sub.allErrors()...)
			continue
		default:
			if dir := sub.consumeDirection(); dir != ast.DirUnspecified {
				currentDir, currentKind = dir, ""
			}
		}

		rest := sub.toks[sub.pos:]
		switch n := len(rest); {
		case currentKind != "":
			// A name, or a prototype: "task t(input a)", "function int f()".
			if name, ok := subroutineName(rest); ok {
				item := ast.ModportItem{Kind: currentKind, Name: name.Text}
				item.Position = p.namePosition(name)
				others = append(others, item)
			} else {
				sub.errorf(at, "25.5", "expected a subroutine name or prototype")
			}
		case currentDir == ast.DirUnspecified:
			sub.errorf(at, "25.5", "expected a direction, import, export or clocking in a modport")
		case n >= 4 && rest[0].Kind == token.KindDot && rest[1].Kind == token.KindIdent &&
			rest[2].Kind == token.KindLParen && rest[n-1].Kind == token.KindRParen:
			item := ast.ModportItem{Kind: "expression", Direction: currentDir, Name: rest[1].Text}
			item.Position = p.namePosition(rest[1])
			if n > 4 {
				item.Expr = parseSpan(rest[3:n-1], false, &p.suppressed)
			}
			others = append(others, item)
		case n == 1 && rest[0].Kind == token.KindIdent:
			ports = append(ports, ast.ModportPort{Position: p.namePosition(rest[0]), Direction: currentDir, Name: rest[0].Text})
		default:
			sub.errorf(at, "25.5", "expected a port name in a modport")
		}
		p.suppressed = append(p.suppressed, sub.allErrors()...)
	}
	return ports, others
}

// subroutineName is the name in a modport's import or export entry: the whole
// entry, or the last identifier before a prototype's argument list.
func subroutineName(toks []preprocessor.Token) (preprocessor.Token, bool) {
	if len(toks) == 1 {
		return toks[0], toks[0].Kind == token.KindIdent
	}
	if len(toks) == 0 || toks[0].Text != "task" && toks[0].Text != "function" {
		return preprocessor.Token{}, false
	}
	end := slices.IndexFunc(toks, func(t preprocessor.Token) bool { return t.Kind == token.KindLParen })
	if end < 0 {
		end = len(toks)
	}
	if end < 2 || toks[end-1].Kind != token.KindIdent {
		return preprocessor.Token{}, false
	}
	// Nothing follows the argument list, no ';' or '=' is loose in it, and a
	// task has no type before its name.
	if end < len(toks) {
		if toks[len(toks)-1].Kind != token.KindRParen || end+1 < len(toks) && toks[end+1].Kind == token.KindAssign {
			return preprocessor.Token{}, false
		}
		if slices.ContainsFunc(toks[end:], func(t preprocessor.Token) bool { return t.Kind == token.KindSemi }) {
			return preprocessor.Token{}, false
		}
		if args := toks[end+1 : len(toks)-1]; len(args) > 0 && (args[0].Kind == token.KindComma || args[len(args)-1].Kind == token.KindComma) {
			return preprocessor.Token{}, false
		}
	}
	if toks[0].Text == "task" && end != 2 && !(end == 3 && (toks[1].Text == "static" || toks[1].Text == "automatic")) && !slices.ContainsFunc(toks[1:end], func(t preprocessor.Token) bool { return t.Kind == token.KindColonColon }) {
		return preprocessor.Token{}, false
	}
	return toks[end-1], true
}

// skipHeaderToSemi consumes tokens up to and including the next top-
// level ';'. Used where the skipped tokens are not kept: a malformed
// modport declaration's recovery path (parseModportDecl), the covergroup
// bin and option forms that carry nothing the AST models (coverage.go),
// and the specify block's items (specify.go). Their remaining content can
// legitimately itself start with what would otherwise look like a new
// declaration. This deliberately has no
// isDeclBoundaryKeyword awareness for that reason -- see
// skipHeaderToSemiStrict below for the narrower variant used where no
// such legitimate content is possible. Depth-aware ( { [ regardless, so
// a port list's or instantiation's own parens can't confuse it.
func (p *parser) skipHeaderToSemi() {
	depth := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			return
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		case token.KindSemi:
			if depth == 0 {
				p.advance()
				return
			}
		}
		p.advance()
	}
}

// endHeader consumes the ';' that ends a header. Anything else before it is
// reported, then skipped so that the body still parses.
func (p *parser) endHeader(clause string) {
	if tok := p.peek(); tok.Kind != token.KindSemi && tok.Kind != token.KindEOF &&
		!(tok.Kind == token.KindKeyword && isDeclBoundaryKeyword(tok.Text)) {
		p.errorf(tok, clause, "expected ';', found %s", describeTok(tok))
		if startsNamedItem(p.toks, p.pos) {
			return
		}
	}
	p.skipHeaderToSemiStrict(clause)
}

// skipHeaderToSemiStrict is skipHeaderToSemi generalized with awareness
// of isDeclBoundaryKeyword, for the subset of skipHeaderToSemi's callers
// -- parseContainer's header, parsePackage (which has no header content
// of its own at all), and all four parseTypedef* variants' trailing ';'
// -- where, by the time this runs, everything the header/typedef can
// legitimately contain (ports, parameter ports, header imports, the
// typedef's own name) has already been parsed, so nothing besides the
// terminator itself or malformed trailing content can remain. Without
// this, a missing ';' here would silently run straight through the next
// declaration's own tokens and steal them -- the same failure mode
// skipProceduralConstruct guards against, the same way: a decl-boundary
// keyword at depth zero stops the scan (unconsumed, left for the next
// parseBody iteration to parse fresh) and records an error, and EOF with
// no ';' ever found is an error too, rather than returning silently.
// No isTypeCastKeyword guard is needed here (contrast collectExprUntil)
// -- nothing expression-shaped, and so nothing that could contain a
// cast, is ever legitimately left for this to scan over.
func (p *parser) skipHeaderToSemiStrict(clause string) {
	p.skipHeader(clause, false)
}

// skipHeader is skipHeaderToSemiStrict, also stopping at a name-led item on a
// new line when named is set. Only a header made of expressions may set it:
// "bind top" followed by "sub u();" and the clauses of a config are legal.
func (p *parser) skipHeader(clause string, named bool) {
	depth := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, clause, "unexpected end of file, expected ';'")
			return
		}
		if named && depth == 0 && startsNamedItem(p.toks, p.pos) {
			p.errorf(tok, clause, "expected ';' before %q", tok.Text)
			return
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrace, token.KindRBrack:
			if depth > 0 {
				depth--
			}
		case token.KindSemi:
			if depth == 0 {
				p.advance()
				return
			}
		case token.KindKeyword:
			if depth == 0 && isDeclBoundaryKeyword(tok.Text) {
				p.errorf(tok, clause, "expected ';' before %q", tok.Text)
				return
			}
		}
		p.advance()
	}
}

// expectHeaderSemi takes the ';' that must come next. Anything else is reported, and
// skipped as far as the next one.
func (p *parser) expectHeaderSemi(clause string) {
	if t := p.peek(); t.Kind == token.KindSemi {
		p.advance()
		return
	} else if t.Kind != token.KindEOF && !(t.Kind == token.KindKeyword && isDeclBoundaryKeyword(t.Text)) {
		p.errorf(t, clause, "expected ';', found %s", describeTok(t))
	}
	p.skipHeaderToSemiStrict(clause)
}

// skipParenGroup consumes a single balanced "(...)" group, the cursor
// expected to be at the opening '('. Used for the condition after a
// do-while's closing "while" (LRM 12.7.6, see continueAfterStatement), which
// the enclosing statement parser reads again from the same tokens. A no-op if the cursor isn't at '(' at
// all (a malformed "for"/"if"/"case" with no header), left for whatever
// follows to fail its own dispatch and recover normally.
func (p *parser) skipParenGroup() {
	if p.peek().Kind != token.KindLParen {
		return
	}
	p.advance() // '('
	p.collectUntil(token.KindRParen)
	if p.peek().Kind == token.KindRParen {
		p.advance()
	}
}

// skipToKeyword consumes tokens up to and including the next occurrence
// of keyword at bracket/paren/brace depth zero. It finds the extent of a
// covergroup (endgroup), of a property or sequence declaration, of a property
// or sequence skipped inside a clocking block, and of a randsequence; the
// callers that build nodes parse the consumed tokens afterwards, as skipBody
// does for a function/task body. It records the same unexpected-EOF error if
// keyword is never reached. Each keyword in openers that appears at depth
// zero starts a nested construct of the same kind, whose own end keyword
// then does not close this one; a nil set means no such nesting.
func (p *parser) skipToKeyword(keyword string, openers map[string]bool) {
	depth := 0
	nested := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, endClause(keyword), "unexpected end of file, expected %s", keyword)
			return
		}
		if tok.Kind == token.KindKeyword {
			if keyword == "endgroup" && tok.Text == "function" {
				// A cross body may declare functions (LRM 19.6.1.3).
				p.advance()
				p.skipToKeyword("endfunction", nil)
				continue
			}
			if outsideBrackets[tok.Text] && tok.Text != keyword && !isEndKeyword(tok.Text) || p.atModuleItem(keyword != "endgroup") {
				p.errorf(tok, endClause(keyword), "expected %s before %q", keyword, tok.Text)
				return
			}
			if openers[tok.Text] {
				// A construct of the same kind opening inside this one, so
				// the next matching end keyword closes THAT, not this. Only
				// the generate-case caller passes a set: a covergroup,
				// property, sequence, clocking block, specify block or
				// checker cannot contain another of its own kind, but a
				// generate case's body routinely contains a procedural one.
				nested++
				p.advance()
				continue
			}
			if depth == 0 && tok.Text == keyword {
				if nested > 0 {
					nested--
					p.advance()
					continue
				}
				p.advance()
				return
			}
			if isEndKeyword(tok.Text) {
				// A container or subroutine end keyword at any depth means
				// this construct's own terminator was never reached -- see
				// skipBody, same reasoning and same failure if it runs on.
				// Left unconsumed for the caller's dispatch.
				p.errorf(tok, endClause(keyword), "expected %s before %q", keyword, tok.Text)
				return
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
		p.advance()
	}
}

// parsePureVirtual parses "pure virtual function/task ...;" at "pure": an
// abstract class method, grammatically a prototype (no possible body) the same
// way extern and a DPI import are, just spelled differently. Qualifiers may
// follow: "pure virtual protected function ..." (LRM 8.21, A.1.9: pure virtual
// { class_item_qualifier } method_prototype). quals holds those written before
// "pure", already consumed and reported. ok is false, with nothing consumed, if
// what follows is not that shape.
func (p *parser) parsePureVirtual(quals map[string]bool) ([]ast.Decl, bool) {
	if !p.pureVirtualAt(0) {
		return nil, false
	}
	quals["pure"], quals["virtual"] = true, true
	n := 2
	for q := p.peekAt(n).Text; classItemQualifiers[q]; q = p.peekAt(n).Text {
		quals[q] = true
		n++
	}
	parse := p.parseFunction
	if p.peekAt(n).Text == "task" {
		parse = p.parseTask
	}
	for range n {
		p.advance()
	}
	d, ok := markPure(parse(true))
	setMethodQuals(quals, d)
	return oneDecl(d, ok)
}

// pureVirtualAt reports whether the tokens from k on are "pure virtual",
// class item qualifiers, then "function" or "task".
func (p *parser) pureVirtualAt(k int) bool {
	if p.peekAt(k).Text != "pure" || p.peekAt(k+1).Text != "virtual" {
		return false
	}
	k += 2
	for classItemQualifiers[p.peekAt(k).Text] {
		k++
	}
	t := p.peekAt(k).Text
	return t == "function" || t == "task"
}

// classItemQualifiers are the qualifiers a pure virtual method's prototype
// may carry, after "pure virtual" (LRM A.1.9).
var classItemQualifiers = map[string]bool{"static": true, "protected": true, "local": true}

// markPure flags a just-parsed prototype as "pure" (LRM 8.21, 18.5.2).
// markMethod records a method's "virtual" and "static" qualifiers.
func markMethod(quals map[string]bool) func(ast.Decl, bool) ([]ast.Decl, bool) {
	return func(d ast.Decl, ok bool) ([]ast.Decl, bool) {
		setMethodQuals(quals, d)
		return oneDecl(d, ok)
	}
}

func setMethodQuals(quals map[string]bool, d ast.Decl) {
	switch n := d.(type) {
	case *ast.Function:
		n.Virtual, n.Static, n.Access = quals["virtual"] || quals["pure"], quals["static"], access(quals)
	case *ast.Task:
		n.Virtual, n.Static, n.Access = quals["virtual"] || quals["pure"], quals["static"], access(quals)
	}
}

// access is the visibility a run of member qualifiers gives (LRM 8.18):
// "local", "protected", or "" for a public member.
func access(quals map[string]bool) string {
	switch {
	case quals["local"]:
		return "local"
	case quals["protected"]:
		return "protected"
	}
	return ""
}

func markPure(d ast.Decl, ok bool) (ast.Decl, bool) {
	switch n := d.(type) {
	case *ast.Function:
		n.Pure, n.Virtual = true, true
	case *ast.Task:
		n.Pure, n.Virtual = true, true
	case *ast.Constraint:
		n.Pure = true
	}
	return d, ok
}

// parseExternContainer parses "extern module name [#(params)] [(ports)];" and
// the interface, program and primitive forms (LRM 23.5), the cursor on
// "extern".
func (p *parser) parseExternContainer() (ast.Decl, bool) {
	p.advance() // "extern"
	n := &ast.ExternContainer{Kind: p.advance().Text}
	if n.Kind == "macromodule" {
		n.Kind = "module"
	}
	if t := p.peek().Text; t == "automatic" || t == "static" {
		p.advance()
	}
	name, ok := p.expectIdent("23.5")
	if !ok {
		return nil, false
	}
	n.Name, n.Position = name.Text, p.namePosition(name)
	for p.peek().Text == "import" {
		imports, ok := p.parseImport()
		if !ok {
			break
		}
		n.Imports = append(n.Imports, imports...)
	}
	p.importNeedsList(len(n.Imports) > 0)
	n.HasParamList = p.peek().Kind == token.KindHash
	n.Params = p.parseParamPortList()
	n.Ports, _, n.NullPorts = p.parsePortEntries()
	p.endHeader("23.5")
	return n, true
}

// parseChecker parses "checker name [(ports)]; ... endchecker [: name]" (LRM
// 17.2), the cursor on "checker".
func (p *parser) parseChecker() (ast.Decl, bool) {
	p.advance()
	name, ok := p.expectIdent("17.2")
	if !ok {
		return nil, false
	}
	n := &ast.Checker{Name: name.Text}
	n.Position = p.namePosition(name)
	if p.peek().Kind == token.KindLParen {
		n.Ports = p.parseAssertionPorts(p.parenGroup())
	}
	p.endHeader("17.2")
	p.closing = n.Name
	body, end, _ := p.parseBody("endchecker")
	n.Body = body
	n.EndLine, n.EndCharacter = end.Line, end.Character
	return n, true
}

// rejectItems reports each of body that is not allowed where it is. It stays in
// the tree.
func (p *parser) rejectItems(body []ast.Decl, clause, message string, bad func(ast.Decl) bool) {
	for _, d := range body {
		if bad(d) {
			pos := d.Pos()
			p.errs = append(p.errs, Error{Clause: clause, File: pos.File, Line: pos.Line, Character: pos.Character, Message: message})
		}
	}
}

// importNeedsList reports a header whose package imports (LRM 26.4) are not
// followed by a parameter port list or a port list, which footnote 1 of
// module_ansi_header requires (Annex A.1.2, and the interface and program
// headers alike). The cursor is after the imports.
func (p *parser) importNeedsList(imported bool) {
	if !imported {
		return
	}
	if k := p.peek().Kind; k != token.KindHash && k != token.KindLParen {
		p.errorf(p.peek(), "26.4", "a package import in a header is followed by a parameter port list or a port list")
	}
}
