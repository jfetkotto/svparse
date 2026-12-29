package parser

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// headerTokens consumes the rest of a one-statement item and returns its
// tokens without the terminating ';'. Like skipHeaderToSemiStrict, which it
// uses, it reports a missing ';' and stops before the next declaration rather
// than eating it.
func (p *parser) headerTokens(clause string) []preprocessor.Token {
	return p.headerTokensVia(func() { p.skipHeaderToSemiStrict(clause) })
}

// headerTokensVia is headerTokens with the skip chosen by the caller, for
// items whose header legitimately contains a declaration keyword (a DPI
// export names "function"), which the strict skip would take for the next
// declaration.
func (p *parser) headerTokensVia(skip func()) []preprocessor.Token {
	start := p.pos
	skip()
	toks := p.toks[start:p.pos]
	if n := len(toks); n > 0 && toks[n-1].Kind == token.KindSemi {
		toks = toks[:n-1]
	}
	return toks
}

// exprHeaderTokens is headerTokens for a header made of expressions, which a
// name-led item on a new line therefore ends.
func (p *parser) exprHeaderTokens(clause string) []preprocessor.Token {
	return p.headerTokensVia(func() { p.skipHeader(clause, true) })
}

// textOf joins tokens back into source-like text, keeping a single space
// wherever the source had any gap between two tokens.
func textOf(toks []preprocessor.Token) string {
	var b strings.Builder
	for i, t := range toks {
		if i > 0 {
			endLine, endChar := toks[i-1].End()
			if t.Line != endLine || t.Character > endChar {
				b.WriteByte(' ')
			}
		}
		b.WriteString(t.Text)
	}
	return b.String()
}

// splitTop splits toks at each depth-zero token of the given kind.
func splitTop(toks []preprocessor.Token, sep token.Kind) [][]preprocessor.Token {
	var out [][]preprocessor.Token
	depth, from := 0, 0
	for i, tok := range toks {
		switch tok.Kind {
		case token.KindLParen, token.KindLBrack, token.KindLBrace, token.KindTickLBrace:
			depth++
		case token.KindRParen, token.KindRBrack, token.KindRBrace:
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				out = append(out, toks[from:i])
				from = i + 1
			}
		}
	}
	return append(out, toks[from:])
}

// parseTimeUnit parses "timeunit v [/ v];" / "timeprecision v;" (LRM 3.14.2.3),
// the cursor on the keyword.
func (p *parser) parseTimeUnit() ([]ast.Decl, bool) {
	start := p.pos
	n := &ast.TimeUnit{Keyword: p.advance().Text}
	parts := splitTop(p.exprHeaderTokens("3.14.2.2"), token.KindQuo)
	// Each is one time literal, and only timeunit takes a divisor.
	if most := map[string]int{"timeunit": 2, "timeprecision": 1}[n.Keyword]; len(parts) > most {
		p.errorf(p.toks[start], "3.14.2.2", "%s takes no '/' divisor", n.Keyword)
	}
	for _, part := range parts {
		if len(part) != 1 || part[0].Kind != token.KindTimeLiteral {
			p.errorf(p.toks[start], "3.14.2.2", "expected one time literal and ';' after %s", n.Keyword)
			break
		}
	}
	n.Value = textOf(parts[0])
	if len(parts) > 1 {
		n.Divisor = textOf(parts[1])
	}
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

// parseDefparam parses "defparam a.b = v, ...;" (LRM 23.10.1). Errors in the
// assignments are kept in p.suppressed and reported by Parse.
func (p *parser) parseDefparam() ([]ast.Decl, bool) {
	start := p.pos
	p.advance()
	n := &ast.Defparam{}
	sub := p.newSubParser(p.exprHeaderTokens("23.10.1"))
	n.Assigns = sub.parseAssignItems()
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

// parseLet parses "let name [(ports)] = expr;" (LRM 11.13).
func (p *parser) parseLet() ([]ast.Decl, bool) {
	p.advance()
	n := &ast.Let{}
	sub := p.newSubParser(p.exprHeaderTokens("11.12"))
	nameTok := sub.peek()
	if nameTok.Kind != token.KindIdent {
		p.errorf(nameTok, "11.12", "expected a name after let, found %s", describeTok(nameTok))
		return nil, true
	}
	sub.advance()
	n.Name = nameTok.Text
	n.Ports = sub.parsePortList()
	if sub.expectKind("11.12", token.KindAssign, "'=' in a let declaration") {
		n.Body = parseSpan(sub.toks[sub.pos:], false, &p.suppressed)
	}
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	n.Position = p.namePosition(nameTok)
	return []ast.Decl{n}, true
}

// parseAlias parses "alias a = b = c;" (LRM 10.12).
func (p *parser) parseAlias() ([]ast.Decl, bool) {
	start := p.pos
	p.advance()
	n := &ast.Alias{}
	for _, part := range splitTop(p.headerTokens("10.11"), token.KindAssign) {
		if e := parseSpan(part, false, &p.suppressed); e != nil {
			n.Nets = append(n.Nets, e)
		}
	}
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

// parseExport parses a package export (LRM 26.6) or a DPI export (LRM 35.7),
// the cursor on "export".
func (p *parser) parseExport() ([]ast.Decl, bool) {
	start := p.pos
	p.advance()
	if p.peek().Kind == token.KindStringLiteral {
		return p.parseDPIExport(start)
	}
	var out []ast.Decl
	parts := splitTop(p.headerTokens("26.6"), token.KindComma)
	if !exportAll(parts) {
		for _, part := range parts {
			if !exportItem(part) {
				p.errorf(p.toks[start], "26.6", "expected \"package::name\", \"package::*\" or \"*::*\" alone after export")
				break
			}
		}
	}
	for _, part := range parts {
		e := &ast.Export{}
		if len(part) >= 3 && part[1].Kind == token.KindColonColon {
			e.Package, e.Member = part[0].Text, part[2].Text
			e.Position = p.namePosition(part[0])
			out = append(out, e)
		}
	}
	return out, true
}

// parseDPIExport parses '"DPI-C" [c_name =] function|task name;', the cursor
// on the spec string.
func (p *parser) parseDPIExport(start int) ([]ast.Decl, bool) {
	n := &ast.DPIExport{Spec: strings.Trim(p.advance().Text, `"`)}
	toks := p.headerTokensVia(p.skipHeaderToSemi)
	if !dpiExport(toks) {
		p.errorf(p.toks[start], "35.7", "expected \"[c_name =] function|task name\" in a DPI export")
	}
	if len(toks) >= 2 && toks[1].Kind == token.KindAssign {
		n.CName = toks[0].Text
		toks = toks[2:]
	}
	if len(toks) >= 2 {
		n.Kind, n.Name = toks[0].Text, toks[1].Text
	}
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

// parseDefaultItem parses the "default" module items: "default clocking name;",
// the clocking declaration "default clocking [name] @(e);" and "default
// disable iff expr;" (LRM 14.12, 16.15). Anything else returns false.
func (p *parser) parseDefaultItem() ([]ast.Decl, bool) {
	start := p.pos
	switch p.peekAt(1).Text {
	case "disable":
		p.advance()
		p.advance()
		toks := p.exprHeaderTokens("16.15")
		if len(toks) > 0 && toks[0].Text == "iff" {
			toks = toks[1:]
		}
		n := &ast.DefaultDisable{Cond: parseSpan(toks, false, &p.suppressed)}
		n.Position = p.spanFrom(start)
		return []ast.Decl{n}, true
	case "clocking":
		if p.peekAt(2).Kind == token.KindIdent && p.peekAt(3).Kind == token.KindSemi {
			p.advance()
			p.advance()
			n := &ast.DefaultClocking{Name: p.advance().Text}
			p.advance() // ';'
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}, true
		}
		p.advance() // "default"
		return oneDecl(p.parseClocking(start, true, false))
	}
	return nil, false
}

// parseBind parses "bind target [: inst, ...] instantiation;" (LRM 23.11), the
// cursor on "bind". One that is not complete is an error, and has no Inst: it
// binds nothing, which must not go unsaid.
func (p *parser) parseBind() ([]ast.Decl, bool) {
	start := p.pos
	p.advance()
	n := &ast.Bind{}
	p.parseBindParts(n, start)
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

func (p *parser) parseBindParts(n *ast.Bind, start int) {
	expected := func(what string) {
		p.errorf(p.peek(), "23.11", "expected %s, found %s", what, describeTok(p.peek()))
		had := len(p.errs)
		p.skipHeaderToSemiStrict("23.11")
		p.errs = p.errs[:had] // the same damage
	}
	var ok bool
	if n.Target, ok = p.bindTargetText(); !ok {
		expected("the target of the bind")
		return
	}
	if p.peek().Kind == token.KindColon {
		if p.pos > start+2 {
			// Only a bind_target_instance is a hierarchical name; before the
			// ':' stands a bind_target_scope.
			p.softErrorf(p.toks[start+1], "23.11", "the target before ':' is the name of a module or interface, not a hierarchical name")
		}
		for more := true; more; more = p.peek().Kind == token.KindComma {
			p.advance() // ':' or ','
			name, ok := p.bindTargetText()
			if !ok {
				expected("the name of an instance to bind into")
				return
			}
			n.Instances = append(n.Instances, name)
		}
	}
	if p.peek().Kind != token.KindIdent {
		expected("the instantiation to bind")
		return
	}
	at, had := p.peek(), len(p.errs)
	decls, _ := p.parseVariableOrInstantiation()
	for _, d := range decls {
		if inst, ok := d.(*ast.Instantiation); ok {
			n.Inst = inst
		}
	}
	if n.Inst == nil && len(p.errs) == had {
		p.errorf(at, "23.11", "what a bind adds is an instance, \"%s name (...);\"", at.Text)
	}
}

// bindTargetText consumes "a.b[3].c", or that after "$root." (LRM A.9.3), and
// returns its text.
func (p *parser) bindTargetText() (string, bool) {
	start := p.pos
	if t := p.peek(); t.Kind == token.KindSystemIdent && t.Text == "$root" && p.peekAt(1).Kind == token.KindDot && p.peekAt(2).Kind == token.KindIdent {
		p.advance()
		p.advance()
	}
	if p.peek().Kind != token.KindIdent {
		return "", false
	}
	p.advance()
	for {
		switch p.peek().Kind {
		case token.KindDot:
			if p.peekAt(1).Kind != token.KindIdent {
				return targetText(p.toks[start:p.pos]), true
			}
			p.advance()
			p.advance()
		case token.KindLBrack:
			p.advance()
			p.collectUntil(token.KindRBrack)
			if p.peek().Kind == token.KindRBrack {
				p.advance()
			}
		default:
			return targetText(p.toks[start:p.pos]), true
		}
	}
}

// targetText is the text of toks, a hierarchical name, without the white space that
// may stand between its tokens (LRM 5.3), so that a name has one spelling. It is kept
// where it ends an escaped identifier (LRM 5.6.1), and between the words of an index.
func targetText(toks []preprocessor.Token) string {
	var b strings.Builder
	for i, t := range toks {
		if i > 0 && (strings.HasPrefix(toks[i-1].Text, `\`) || isWord(toks[i-1].Text) && isWord(t.Text)) {
			b.WriteByte(' ')
		}
		b.WriteString(t.Text)
	}
	return b.String()
}

func isWord(s string) bool {
	return s != "" && (s[0] == '_' || '0' <= s[0] && s[0] <= '9' || 'a' <= s[0]|0x20 && s[0]|0x20 <= 'z')
}

// elabTaskNames are the elaboration system tasks LRM 20.10.1 allows as module
// and generate items.
var elabTaskNames = map[string]bool{"$fatal": true, "$error": true, "$warning": true, "$info": true}

// parseElabTask parses "$fatal [(finish_number [, args])];" or "$error",
// "$warning", "$info" with optional arguments, written where a module or
// generate item goes (LRM 20.10.1).
func (p *parser) parseElabTask() *ast.ElabTask {
	start := p.pos
	name := p.peek().Text
	p.collectUntil(token.KindSemi)
	n := &ast.ElabTask{Name: name}
	if call, ok := parseSpan(p.toks[start:p.pos], false, &p.suppressed).(*ast.Call); ok {
		n.Args = call.Args
	}
	p.expectKind("20.10.1", token.KindSemi, "';'")
	n.Position = p.spanFrom(start)
	return n
}
