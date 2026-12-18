package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseClocking parses a clocking block (LRM 14.3), the cursor on "clocking".
// start is the index of the first token of the construct, which is a
// preceding "default" or "global" when isDefault or isGlobal is set (the
// caller has consumed it).
//
// Items are read one ';'-terminated header at a time. Assertion declarations
// nested in the block (property, sequence, let) are skipped without building
// nodes: ast.PropertyDecl, SequenceDecl and Let are built only at container
// scope.
func (p *parser) parseClocking(start int, isDefault, isGlobal bool) (ast.Decl, bool) {
	kw := p.advance() // "clocking"
	n := &ast.Clocking{Default: isDefault, Global: isGlobal}
	n.Position = p.namePosition(kw)
	if tok := p.peek(); tok.Kind == token.KindIdent {
		p.advance()
		n.Name = tok.Text
		n.Position = p.namePosition(tok)
	} else if !isDefault && !isGlobal {
		p.errorf(tok, "14.3", "only a default clocking block may be unnamed") // LRM 14.3
	}
	sub := p.newSubParser(p.headerTokens("14.3"))
	if sub.peek().Kind == token.KindAt {
		n.Event = sub.parseClockingEvent("14.3")
	}
	sub.expectEnd("14.3", "';' after the clocking event")
	p.suppressed = append(p.suppressed, sub.allErrors()...)

	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "14.3", "unexpected end of file, expected endclocking")
			return n, true
		}
		if tok.Kind == token.KindKeyword {
			switch tok.Text {
			case "endclocking":
				n.EndLine, n.EndCharacter = tok.Line, tok.Character
				p.advance()
				p.skipEndLabel(n.Name)
				return n, true
			case "property":
				p.advance()
				p.skipToKeyword("endproperty", nil)
				p.skipEndLabel("")
				continue
			case "sequence":
				p.advance()
				p.skipToKeyword("endsequence", nil)
				p.skipEndLabel("")
				continue
			case "let":
				p.advance()
				p.skipHeaderToSemiStrict("14.3")
				continue
			}
			if isEndKeyword(tok.Text) || outsideBrackets[tok.Text] || p.atModuleItem(true) {
				p.errorf(tok, "14.3", "expected endclocking, found %s", tok.Text)
				return n, true
			}
		}
		itemStart := p.pos
		if isGlobal {
			p.errorf(tok, "14.14", "a global clocking block declares no items")
		} else if tok.Kind == token.KindSemi {
			p.errorf(tok, "14.3", "expected a clocking item, found ';'")
		}
		if item, ok := p.parseClockingItem(); ok {
			n.Items = append(n.Items, item)
		}
		if p.pos == itemStart {
			p.advance() // never stand still
		}
	}
}

// parseClockingItem parses "default input [skew] output [skew];" or
// "direction [skew] name [= expr] {, name [= expr]};" (LRM 14.3).
func (p *parser) parseClockingItem() (ast.ClockingItem, bool) {
	var item ast.ClockingItem
	first := p.peek()
	toks := p.headerTokens("14.3")
	if len(toks) == 0 {
		return item, false
	}
	item.Position = p.tokensSpan(toks)
	sub := p.newSubParser(toks)
	if t := sub.peek(); t.Kind == token.KindKeyword && t.Text == "default" {
		item.Default = true
		sub.advance()
	}
	dirs := 0
	for {
		t := sub.peek()
		if t.Kind != token.KindKeyword || !(t.Text == "input" || t.Text == "output" || t.Text == "inout") || dirs == 2 {
			break
		}
		sub.advance()
		dirs++
		if item.Direction != "" {
			item.Direction += " "
		}
		item.Direction += t.Text
		skew := sub.clockingSkew()
		switch t.Text {
		case "output":
			item.OutputSkew = skew
		default:
			item.InputSkew = skew
		}
	}
	if item.Direction == "" && !item.Default {
		p.suppressed = append(p.suppressed, Error{Clause: "14.3", File: first.File, Line: first.Line, Character: first.Character, Message: "expected a clocking direction"})
		return item, true
	}
	if item.Default {
		item.Direction = ""
		sub.expectEnd("14.3", "';' after the default skews")
		p.suppressed = append(p.suppressed, sub.allErrors()...)
		return item, true
	}
	for _, part := range splitTop(sub.toks[sub.pos:], token.KindComma) {
		if len(part) == 0 || part[0].Kind != token.KindIdent {
			at := first
			if len(part) > 0 {
				at = part[0]
			}
			sub.errorf(at, "14.3", "expected a clocking signal name")
			continue
		}
		sig := ast.ClockingSignal{Name: part[0].Text, Position: p.namePosition(part[0])}
		switch {
		case len(part) > 2 && part[1].Kind == token.KindAssign:
			sig.Expr = parseSpan(part[2:], false, &p.suppressed)
		case len(part) > 1:
			sub.errorf(part[1], "14.3", "unexpected %s after clocking signal %q", describeTok(part[1]), part[0].Text)
		}
		item.Signals = append(item.Signals, sig)
	}
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	return item, true
}

// clockingSkew consumes an optional clocking skew, "#1", "#1step",
// "negedge", "posedge #2" (LRM 14.4), and returns its text.
func (p *parser) clockingSkew() string {
	start := p.pos
	if t := p.peek(); t.Kind == token.KindKeyword && (t.Text == "posedge" || t.Text == "negedge" || t.Text == "edge") {
		p.advance()
	}
	if p.peek().Kind == token.KindHash {
		p.advance()
		if p.peek().Kind == token.KindLParen {
			p.advance()
			p.collectUntil(token.KindRParen)
			if p.peek().Kind == token.KindRParen {
				p.advance()
			}
		} else {
			p.advance()
			if t := p.peek(); t.Kind == token.KindIdent && t.Text == "step" {
				p.advance() // "1step": the lexer splits the number from its unit
			}
		}
	}
	return textOf(p.toks[start:p.pos])
}

// expectEnd reports anything left of a header that has been read in full.
func (p *parser) expectEnd(clause, wanted string) {
	if t := p.peek(); t.Kind != token.KindEOF {
		p.errorf(t, clause, "expected %s, found %s", wanted, describeTok(t))
	}
}
