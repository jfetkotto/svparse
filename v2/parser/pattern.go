package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/token"
)

// This file parses the patterns of pattern matching (LRM 12.6): after
// "matches" in an if condition and in the items of "case (x) matches".

// atTripleAnd reports whether the cursor is at "&&&", which the lexer gives
// as "&&" followed straight away by "&".
func (p *parser) atTripleAnd() bool {
	a, b := p.peek(), p.peekAt(1)
	return a.Kind == token.KindAndAnd && b.Kind == token.KindAmp &&
		a.Line == b.Line && b.Character == a.Character+2
}

// parseGuard parses "&&& expr" after a pattern, if present.
func (p *parser) parseGuard() ast.Expr {
	if !p.atTripleAnd() {
		return nil
	}
	p.advance()
	p.advance()
	return p.withoutTripleAnd(p.parseExpr)
}

func (p *parser) withoutTripleAnd(f func() ast.Expr) ast.Expr {
	saved := p.stopTripleAnd
	p.stopTripleAnd = true
	defer func() { p.stopTripleAnd = saved }()
	return f()
}

// parsePattern parses one pattern (LRM A.6.7.1):
//
//	pattern ::= ( pattern ) | .name | .* | constant_expression
//	          | tagged member [ pattern ]
//	          | '{ pattern, ... } | '{ member : pattern, ... }
func (p *parser) parsePattern() ast.Expr {
	if !p.enterExpr() {
		return p.tooDeep()
	}
	defer p.leaveExpr()
	start := p.pos
	tok := p.peek()
	switch {
	case tok.Kind == token.KindLParen:
		p.advance()
		pat := p.parsePattern()
		p.expectKind(token.KindRParen, "')' to close the pattern")
		return pat
	case tok.Kind == token.KindDot:
		p.advance()
		if p.peek().Text == "*" { // ". *", written apart
			p.advance()
			return finish(p, start, &ast.PatternWild{})
		}
		name, ok := p.expectIdent()
		if !ok {
			return p.emptyBad()
		}
		return finish(p, start, &ast.PatternBind{Name: name.Text})
	case tok.Kind == token.KindDotStar:
		p.advance()
		return finish(p, start, &ast.PatternWild{})
	case tok.Kind == token.KindKeyword && tok.Text == "tagged":
		p.advance()
		name, ok := p.expectIdent()
		if !ok {
			return p.emptyBad()
		}
		t := &ast.PatternTagged{Member: name.Text}
		if p.patternFollows() {
			t.Sub = p.parsePattern()
		}
		return finish(p, start, t)
	case tok.Kind == token.KindTickLBrace:
		p.advance()
		s := &ast.PatternStruct{}
		for p.peek().Kind != token.KindRBrace && p.peek().Kind != token.KindEOF {
			name := ""
			if p.peek().Kind == token.KindIdent && p.peekAt(1).Kind == token.KindColon {
				name = p.advance().Text
				p.advance()
			}
			before := p.pos
			s.Names = append(s.Names, name)
			s.Items = append(s.Items, p.parsePattern())
			if p.peek().Kind != token.KindComma {
				break
			}
			p.advance()
			if p.pos == before {
				break
			}
		}
		p.expectKind(token.KindRBrace, "'}' to close the pattern")
		return finish(p, start, s)
	}
	return p.withoutTripleAnd(p.parseExpr)
}

// patternFollows reports whether a sub-pattern follows "tagged Member": not
// when the cursor is at the end of the pattern.
func (p *parser) patternFollows() bool {
	switch tok := p.peek(); tok.Kind {
	case token.KindColon, token.KindRParen, token.KindComma, token.KindRBrace,
		token.KindSemi, token.KindEOF:
		return false
	case token.KindKeyword:
		return tok.Text == "tagged"
	}
	return !p.atTripleAnd()
}
