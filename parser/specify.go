package parser

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseSpecify parses "specify { specify_item } endspecify" (LRM Annex A.7),
// the cursor on "specify".
func (p *parser) parseSpecify() ([]ast.Decl, bool) {
	start := p.pos
	p.advance()
	n := &ast.Specify{}
	for {
		tok := p.peek()
		switch {
		case tok.Kind == token.KindKeyword && tok.Text == "endspecify":
			p.advance()
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}, true
		case tok.Kind == token.KindEOF || tok.Kind == token.KindKeyword && isEndKeyword(tok.Text):
			p.errorf(tok, "30.3", "expected endspecify, found %s", describeTok(tok))
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}, true
		case tok.Kind == token.KindKeyword && tok.Text != "specparam" && tok.Text != "if" && tok.Text != "ifnone" &&
			(isDeclStartKeyword(tok.Text) || proceduralStartKeywords[tok.Text] || tok.Text == "assign"):
			// A module item: "endspecify" is missing, as while it is being
			// typed. What follows is read as the items it is.
			p.errorf(tok, "30.3", "expected endspecify before %q", tok.Text)
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}, true
		}
		before := p.pos
		n.Items = append(n.Items, p.parseSpecifyItem()...)
		if p.pos == before {
			p.advance() // never stand still
		}
	}
}

func (p *parser) parseSpecifyItem() []ast.Decl {
	p.skipAttributeInstances()
	start := p.pos
	tok := p.peek()
	switch {
	case tok.Text == "specparam":
		decls, _ := p.parseParameterDecl()
		return decls
	case tok.Text == "pulsestyle_onevent" || tok.Text == "pulsestyle_ondetect" ||
		tok.Text == "showcancelled" || tok.Text == "noshowcancelled":
		p.advance()
		n := &ast.PulseStyle{Keyword: tok.Text, Outputs: p.pathTerminals()}
		p.expectSemi("30.3")
		n.Position = p.spanFrom(start)
		return []ast.Decl{n}
	case tok.Kind == token.KindLParen || tok.Text == "if" || tok.Text == "ifnone":
		if n := p.parsePathDecl(); n != nil {
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}
		}
		p.skipHeaderToSemi()
		return nil
	case tok.Kind == token.KindSystemIdent:
		if n := p.parseTimingCheck(); n != nil {
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}
		}
		return nil
	case tok.Kind == token.KindSemi:
		p.advance()
		return nil
	}
	p.errorf(tok, "30.3", "unexpected %s in a specify block", describeTok(tok))
	p.skipSpecifyItem()
	return nil
}

// skipSpecifyItem skips what cannot be read as a specify item, up to its ';'.
// It stops short of an end keyword or a module item, which is where the block
// ends if "endspecify" was never typed, so the damage stays in the block.
func (p *parser) skipSpecifyItem() {
	p.advance() // the token that was reported, so that the scan moves
	depth := 0
	for {
		tok := p.peek()
		switch {
		case tok.Kind == token.KindEOF:
			return
		case depth == 0 && tok.Kind == token.KindKeyword && tok.Text != "specparam" &&
			(isEndKeyword(tok.Text) || isDeclStartKeyword(tok.Text) || proceduralStartKeywords[tok.Text] || tok.Text == "assign"):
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

// pathTerminal parses "name", "iface.name" and either with a bit or part
// select (LRM A.7.3).
func (p *parser) pathTerminal() ast.Expr {
	start := p.pos
	if _, ok := p.expectIdent("30.4"); !ok {
		return p.emptyBad()
	}
	if p.peek().Kind == token.KindDot {
		p.advance()
		p.expectIdent("30.4")
	}
	if p.peek().Kind == token.KindLBrack {
		depth := 0
		for k := p.peek().Kind; k != token.KindEOF && k != token.KindSemi; k = p.peek().Kind {
			p.advance()
			if k == token.KindLBrack {
				depth++
			} else if k == token.KindRBrack {
				if depth--; depth == 0 {
					break
				}
			}
		}
	}
	return parseSpan(p.toks[start:p.pos], false, &p.suppressed)
}

func (p *parser) pathTerminals() []ast.Expr {
	out := []ast.Expr{p.pathTerminal()}
	for p.peek().Kind == token.KindComma {
		p.advance()
		out = append(out, p.pathTerminal())
	}
	return out
}

func (p *parser) polarity() string {
	if t := p.peek().Text; t == "+" || t == "-" {
		p.advance()
		return t
	}
	return ""
}

// pathConnection consumes "=>" or "*>", with the polarity before it. The
// lexer has no such operators: they arrive as "=" ">", "*" ">", or with the
// polarity as "+=" ">".
func (p *parser) pathConnection(n *ast.PathDecl) bool {
	n.Polarity = p.polarity()
	switch t := p.peek().Text; {
	case t == "=" || t == "*":
		n.Full = t == "*"
	case (t == "+=" || t == "-=") && n.Polarity == "":
		n.Polarity = t[:1]
	default:
		p.errorf(p.peek(), "30.4", "expected '=>' or '*>', found %s", describeTok(p.peek()))
		return false
	}
	p.advance()
	return p.expectKind("30.4", token.KindGt, "'>' to complete the path operator")
}

// parsePathDecl parses a module path declaration, state dependent or not (LRM
// A.7.2).
func (p *parser) parsePathDecl() *ast.PathDecl {
	n := &ast.PathDecl{}
	switch p.peek().Text {
	case "ifnone":
		p.advance()
		n.IfNone = true
	case "if":
		p.advance()
		n.Cond, _ = p.readParenExpr()
	}
	if !p.expectKind("30.4", token.KindLParen, "'(' to open the path") {
		return nil
	}
	if t := p.peek().Text; t == "posedge" || t == "negedge" || t == "edge" {
		p.advance()
		n.Edge = t
	}
	n.Inputs = p.pathTerminals()
	if !p.pathConnection(n) {
		return nil
	}
	if p.peek().Kind == token.KindLParen {
		p.advance()
		n.Outputs = p.pathTerminals()
		switch p.peek().Kind {
		case token.KindPlusColon, token.KindMinusColon: // "+:" is one token
			n.DataPolarity = p.advance().Text[:1]
		default:
			n.DataPolarity = p.polarity()
			if !p.expectKind("30.4", token.KindColon, "':' before the data source") {
				return nil
			}
		}
		n.DataSource = p.parseExpr()
		if !p.expectKind("30.4", token.KindRParen, "')' after the data source") {
			return nil
		}
	} else {
		n.Outputs = p.pathTerminals()
	}
	if !p.expectKind("30.4", token.KindRParen, "')' to close the path") || !p.expectKind("30.4", token.KindAssign, "'=' before the path delays") {
		return nil
	}
	at := p.peek()
	// "(1, 2)" is a list in parentheses; "(1 + 2) * 3, 4" is not.
	paren := at.Kind == token.KindLParen && p.peekAt(p.skipBalanced(0)).Kind == token.KindSemi
	if paren {
		p.advance()
	}
	for {
		n.Delays = append(n.Delays, p.parseMinTypMax())
		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance()
	}
	if paren && !p.expectKind("30.4", token.KindRParen, "')' to close the path delays") {
		return nil
	}
	switch len(n.Delays) {
	case 1, 2, 3, 6, 12:
	default:
		p.errorf(at, "30.5", "a path takes 1, 2, 3, 6 or 12 delays, not %d", len(n.Delays))
	}
	p.expectSemi("30.4")
	return n
}

// timingChecks gives, for each system timing check, how many leading
// arguments are events, and the fewest and most arguments (LRM A.7.5.1).
var timingChecks = map[string]struct {
	events, min, max int
	clause           string
}{
	"$setup": {2, 3, 4, "31.3.1"}, "$hold": {2, 3, 4, "31.3.2"}, "$setuphold": {2, 4, 9, "31.3.3"},
	"$removal": {2, 3, 4, "31.3.4"}, "$recovery": {2, 3, 4, "31.3.5"}, "$recrem": {2, 4, 9, "31.3.6"},
	"$skew": {2, 3, 4, "31.4.1"}, "$timeskew": {2, 3, 6, "31.4.2"}, "$fullskew": {2, 4, 7, "31.4.3"},
	"$width": {1, 2, 4, "31.4.4"}, "$period": {1, 2, 3, "31.4.5"}, "$nochange": {2, 4, 5, "31.4.6"},
}

func (p *parser) parseTimingCheck() *ast.TimingCheck {
	name := p.advance()
	shape, known := timingChecks[name.Text]
	if !known {
		p.errorf(name, "31.2", "%s is not a timing check", name.Text)
		p.skipHeaderToSemi()
		return nil
	}
	n := &ast.TimingCheck{Name: name.Text}
	if !p.expectKind("31.2", token.KindLParen, "'(' after "+name.Text) {
		p.skipHeaderToSemi()
		return nil
	}
	groups, end, closed := preprocessor.SplitBalancedArgs(p.toks[:p.parenGroupLimit()], p.pos)
	p.pos = end
	if !closed {
		p.errorf(name, "31.2", "unterminated argument list of %s", name.Text)
	}
	if len(groups) < shape.min || len(groups) > shape.max {
		p.errorf(name, shape.clause, "%s takes %d to %d arguments, not %d", name.Text, shape.min, shape.max, len(groups))
	}
	for i, group := range groups {
		arg := p.timingArg(group, i < shape.events)
		if arg.X == nil {
			arg.Position = p.namePosition(name)
			if i < shape.min {
				p.errorf(name, "31.2", "argument %d of %s is required", i+1, name.Text)
			}
		}
		n.Args = append(n.Args, arg)
	}
	p.expectSemi("31.2")
	return n
}

// timingArg parses one argument: an expression, or, for an event, "[edge]
// terminal [&&& condition]" (LRM A.7.5.3).
func (p *parser) timingArg(group []preprocessor.Token, event bool) ast.TimingArg {
	var a ast.TimingArg
	if len(group) == 0 {
		return a
	}
	a.Position = p.tokensSpan(group)
	sub := p.newSubParser(group)
	if t := sub.peek().Text; event && (t == "posedge" || t == "negedge" || t == "edge") {
		sub.advance()
		a.Edge = t
		if t == "edge" && sub.peek().Kind == token.KindLBrack {
			sub.advance()
			var text strings.Builder
			for k := sub.peek().Kind; k != token.KindRBrack && k != token.KindEOF; k = sub.peek().Kind {
				if tok := sub.advance(); tok.Kind == token.KindComma {
					a.Descriptors = append(a.Descriptors, text.String())
					text.Reset()
				} else {
					text.WriteString(tok.Text)
				}
			}
			a.Descriptors = append(a.Descriptors, text.String())
			sub.expectKind("31.5", token.KindRBrack, "']' to close the edge descriptors")
		}
	}
	a.X = sub.withoutTripleAnd(sub.parseMinTypMax)
	if event && sub.atTripleAnd() {
		for range 2 { // "&&" "&"
			sub.advance()
		}
		a.Cond = sub.parseExpr()
	}
	sub.expectEnd("31.5", "',' or ')' after the argument")
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	return a
}
