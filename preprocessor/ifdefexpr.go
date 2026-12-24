package preprocessor

import "github.com/jfetkotto/svparse/v2/token"

// maxIfdefDepth bounds the nesting of a conditional expression.
const maxIfdefDepth = 256

// condition reads what follows `ifdef, `ifndef or `elsif: a macro name, which
// is true if the macro is defined, or since IEEE 1800-2023 a parenthesised
// expression of names with "!", "&&", "||", "->" and "<->" (LRM 22.6). ok is
// false if it is neither. With decided set, the chain's branch is already
// chosen: the condition is read, and no macro is looked up, so that it is not
// recorded as one this text depends on.
func (p *preprocessor) condition(directive Token, src *tokenSource, decided bool) (value, ok bool) {
	first, ok := p.next(src)
	switch {
	case !ok:
		return false, false
	case first.Kind == token.KindIdent:
		return !decided && p.defined(first.Text), true
	case first.Kind != token.KindLParen:
		return false, false
	}
	c := condReader{p: p, src: src, directive: directive, line: first.Line, decided: decided}
	value = c.expression(0)
	return value, c.expect(token.KindRParen) && !c.failed
}

type condReader struct {
	p         *preprocessor
	src       *tokenSource
	directive Token
	// line is the directive's. The expression ends with it, so that one left
	// open does not take the code below.
	line    int
	decided bool
	failed  bool
}

func (c *condReader) peek() Token {
	t, ok := c.p.peek(c.src)
	if !ok || nextLine(c.directive, t, c.line) {
		c.failed = true
		return Token{}
	}
	return t
}

func (c *condReader) advance() { c.p.next(c.src) }

func (c *condReader) expect(kind token.Kind) bool {
	if c.failed || c.peek().Kind != kind {
		c.failed = true
		return false
	}
	c.advance()
	return true
}

// condPrecedence ranks the binary operators, as in any expression (LRM
// 11.3.2): "->" and "<->" bind loosest and group to the right.
var condPrecedence = map[token.Kind]int{
	token.KindArrow: 1, token.KindEquiv: 1, token.KindOrOr: 2, token.KindAndAnd: 3,
}

// expression reads operators that bind at least as tightly as min.
func (c *condReader) expression(min int) bool {
	left := c.operand(0)
	for !c.failed {
		op := c.peek().Kind
		prec := condPrecedence[op]
		if prec == 0 || prec < min {
			break
		}
		c.advance()
		next := prec + 1
		if prec == 1 {
			next = prec
		}
		right := c.expression(next)
		switch op {
		case token.KindArrow:
			left = !left || right
		case token.KindEquiv:
			left = left == right
		case token.KindOrOr:
			left = left || right
		case token.KindAndAnd:
			left = left && right
		}
	}
	return left
}

func (c *condReader) operand(depth int) bool {
	t := c.peek()
	if c.failed || depth > maxIfdefDepth {
		c.failed = true
		return false
	}
	c.advance()
	switch {
	case t.Kind == token.KindIdent:
		return !c.decided && c.p.defined(t.Text)
	case t.Text == "!":
		return !c.operand(depth + 1)
	case t.Kind == token.KindLParen:
		if c.p.condDepth++; c.p.condDepth > maxIfdefDepth {
			c.failed = true
			return false
		}
		defer func() { c.p.condDepth-- }()
		v := c.expression(0)
		c.expect(token.KindRParen)
		return v
	}
	c.failed = true
	return false
}

func (p *preprocessor) defined(name string) bool {
	_, ok := p.lookup(name)
	return ok
}
