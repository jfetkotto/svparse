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

// parseGuard parses "&&& operand { &&& operand }" after a pattern, if present
// (LRM A.6.6 cond_predicate). An operand is an expression, or "expr matches
// pattern" which binds more variables for the operands after it. The result
// is the operands alone: a chain of them is a left-nested "&&&" Binary, and
// there is no result when no "&&&" follows.
func (p *parser) parseGuard() ast.Expr { return p.parseGuardBP(bpLowest) }

// parseGuardBP is parseGuard with its operands, and the closing pattern of a
// later "matches" operand, bound at minBP or tighter: a condition in
// "x matches p &&& g ? a : b" ends at the '?', so g may not be a conditional
// itself and "&&& y matches 6 ? a : b" ends its pattern at the '?' (LRM
// 11.4.11, 12.6.3).
func (p *parser) parseGuardBP(minBP int) ast.Expr {
	return p.parseGuardFrom(nil, p.pos, minBP)
}

// parseGuardFrom is parseGuardBP continuing the chain that begins with first
// (nil for none) at token index from, so a whole cond_predicate is one flat,
// left-nested "&&&" chain whatever clause it starts with.
func (p *parser) parseGuardFrom(first ast.Expr, from, minBP int) ast.Expr {
	guard := first
	for p.atTripleAnd() {
		start := from
		if guard == nil {
			start = p.pos
		}
		p.advance()
		p.advance()
		op := p.withoutTripleAnd(func() ast.Expr { return p.parseExprBP(minBP) })
		if p.atMatches() {
			p.advance()
			op = finish(p, start, &ast.Binary{Op: "matches", X: op, Y: p.parsePatternBP(minBP)})
		}
		if guard == nil {
			guard = op
		} else {
			guard = finish(p, start, &ast.Binary{Op: "&&&", X: guard, Y: op})
		}
	}
	return guard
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
func (p *parser) parsePattern() ast.Expr { return p.parsePatternBP(bpLowest) }

// parsePatternBP is parsePattern with the pattern's closing constant_expression
// bound at minBP or tighter. A conditional's "x matches 5 ? a : b" passes
// bpCond+1 so the '?' ends the pattern instead of continuing it as
// "5 ? a : b" (LRM 11.4.11, A.6.6).
func (p *parser) parsePatternBP(minBP int) ast.Expr {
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
		p.expectKind("12.6", token.KindRParen, "')' to close the pattern")
		return pat
	case tok.Kind == token.KindDot:
		p.advance()
		if p.peek().Text == "*" { // ". *", written apart
			p.advance()
			return finish(p, start, &ast.PatternWild{})
		}
		name, ok := p.expectIdent("12.6")
		if !ok {
			return p.emptyBad()
		}
		return finish(p, start, &ast.PatternBind{Name: name.Text})
	case tok.Kind == token.KindDotStar:
		p.advance()
		return finish(p, start, &ast.PatternWild{})
	case tok.Kind == token.KindKeyword && tok.Text == "tagged":
		p.advance()
		name, ok := p.expectIdent("12.6")
		if !ok {
			return p.emptyBad()
		}
		t := &ast.PatternTagged{Member: name.Text}
		if p.patternFollows() {
			t.Sub = p.parsePatternBP(minBP)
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
		p.expectKind("12.6", token.KindRBrace, "'}' to close the pattern")
		return finish(p, start, s)
	}
	return p.withoutTripleAnd(func() ast.Expr { return p.parseExprBP(minBP) })
}

// patternFollows reports whether a sub-pattern follows "tagged Member": not
// when the cursor is at the end of the pattern.
func (p *parser) patternFollows() bool {
	switch tok := p.peek(); tok.Kind {
	case token.KindColon, token.KindRParen, token.KindComma, token.KindRBrace,
		token.KindSemi, token.KindQuest, token.KindEOF:
		return false
	case token.KindKeyword:
		return tok.Text == "tagged"
	}
	return !p.atTripleAnd()
}
