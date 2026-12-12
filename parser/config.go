package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseConfig parses a configuration declaration (LRM 33.4), the cursor on
// "config". Design cells and rules are read as text; resolving them belongs to
// elaboration.
func (p *parser) parseConfig() (ast.Decl, bool) {
	p.advance() // "config"
	nameTok, ok := p.expectIdent("33.4")
	if !ok {
		return nil, false
	}
	n := &ast.Config{Name: nameTok.Text}
	n.Position = p.namePosition(nameTok)
	p.expectHeaderSemi("33.4")

	designs, rules := 0, 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "33.4", "unexpected end of file, expected endconfig")
			return n, true
		}
		if tok.Kind == token.KindKeyword {
			switch tok.Text {
			case "endconfig":
				if designs == 0 {
					p.errorf(tok, "33.4", "expected a design statement before endconfig")
				}
				n.EndLine, n.EndCharacter = tok.Line, tok.Character
				p.advance()
				p.skipEndLabel(n.Name)
				return n, true
			case "design":
				p.advance()
				prevDot := false
				toks := p.headerTokens("33.4")
				if designs++; designs > 1 || rules > 0 {
					p.errorf(tok, "33.4", "a configuration has one design statement, before its rules")
				} else if !designList(toks) {
					p.errorf(tok, "33.4", "expected \"[library.]cell\" names after design")
				}
				for _, t := range toks {
					switch {
					case t.Kind == token.KindDot:
						prevDot = true
						continue
					case prevDot && len(n.Design) > 0:
						n.Design[len(n.Design)-1] += "." + t.Text
					default:
						n.Design = append(n.Design, t.Text)
					}
					prevDot = false
				}
				continue
			case "default", "instance", "cell":
				start := p.pos
				p.advance()
				rule := ast.ConfigRule{Kind: tok.Text}
				toks := p.headerTokens("33.4")
				if rules++; !configRule(tok.Text, toks) {
					p.errorf(tok, "33.4.1", "malformed %s rule", tok.Text)
				}
				rule.Text = textOf(toks)
				rule.Position = p.spanFrom(start)
				n.Rules = append(n.Rules, rule)
				continue
			case "localparam", "parameter":
				if decls, ok := p.parseDecl(); ok {
					n.Body = append(n.Body, decls...)
				}
				continue
			}
			if isEndKeyword(tok.Text) || udpBoundaryKeywords[tok.Text] || outsideBrackets[tok.Text] && tok.Text != "endconfig" && tok.Text != "endprimitive" {
				p.errorf(tok, "33.4", "expected endconfig, found %s", tok.Text)
				return n, true
			}
		}
		before := p.pos
		p.errorf(tok, "33.4", "unexpected token %q in a configuration", tok.Text)
		p.skipHeaderToSemiStrict("33.4")
		if p.pos == before {
			p.advance()
		}
	}
}
