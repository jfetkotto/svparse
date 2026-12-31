package parser

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseProceduralItem parses one `initial`, `final`, `always*` or `assign`
// item at container scope (LRM 9.2, 10.3), the cursor on its keyword.
//
// The extent comes from skipProceduralConstruct, so declaration boundaries
// and recovery do not depend on the statement grammar. The tokens it consumed
// are then parsed by a bounded sub-parser, and any error from that parse is
// held in p.suppressed like the ones from subroutine bodies, for Parse to
// report after the declaration errors.
func (p *parser) parseProceduralItem() ast.Decl {
	start := p.pos
	kw := p.advance()
	bodyStart, errsBefore := p.pos, len(p.errs)
	p.skipProceduralConstruct()
	sub := p.newSubParser(p.toks[bodyStart:p.pos])

	var d ast.Decl
	var setPos func(ast.Position)
	switch kw.Text {
	case "initial":
		n := &ast.Initial{Body: sub.parseItemBody()}
		d, setPos = n, func(pos ast.Position) { n.Position = pos }
	case "final":
		at := sub.peek()
		n := &ast.Final{Body: sub.parseItemBody()}
		sub.rejectNull(at, kw.Text, n.Body)
		d, setPos = n, func(pos ast.Position) { n.Position = pos }
	case "assign":
		n := sub.parseContinuousAssign()
		d, setPos = n, func(pos ast.Position) { n.Position = pos }
	default:
		at := sub.peek()
		n := &ast.Always{Kind: kw.Text, Body: sub.parseItemBody()}
		sub.rejectNull(at, kw.Text, n.Body)
		d, setPos = n, func(pos ast.Position) { n.Position = pos }
	}
	p.giveBackElse(sub, bodyStart, errsBefore)
	setPos(p.spanFrom(start))
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	return d
}

// rejectNull reports an always or final block whose statement is a lone ";":
// always_construct takes a statement and final_construct a
// function_statement, neither of which may be null, unlike initial's
// statement_or_null (LRM A.6.2, 9.2.2, 9.2.3).
func (p *parser) rejectNull(at preprocessor.Token, kw string, body ast.Stmt) {
	if _, null := body.(*ast.Null); null {
		p.errorf(at, "A.6.2", "%s takes a statement, not an empty one", kw)
	}
}

// giveBackElse undoes the skip's treatment of a following "else" as the
// rest of this item: an else the item's own statement did not consume (the
// statement is not an if, or is a continuous assignment) belongs to an
// enclosing generate-if ("if (c) assign a = b; else assign a = d;"). The
// cursor moves back to it. sub must be the sub-parser over p.toks[from:p.pos].
//
// Errors the skip recorded (those after the first errsBefore) from the else
// onwards are dropped with it: they came from reading the enclosing
// construct's tokens as this item's ("if (a) assign x = y; else if (b)
// initial ..." reported the initial).
func (p *parser) giveBackElse(sub *parser, from, errsBefore int) {
	tok := sub.peek()
	if tok.Kind != token.KindKeyword || tok.Text != "else" {
		return
	}
	p.pos = from + sub.pos
	kept := p.errs[:errsBefore]
	for _, e := range p.errs[errsBefore:] {
		if e.File != tok.File || e.Line < tok.Line || (e.Line == tok.Line && e.Character < tok.Character) {
			kept = append(kept, e)
		}
	}
	p.errs = kept
}

// parseItemBody parses the single statement of a procedural block. Anything
// left after it (stray tokens skipProceduralConstruct happened to include) is
// dropped: the block's extent was already settled by the skip.
func (p *parser) parseItemBody() ast.Stmt {
	return p.parseStatement()
}

// parseContinuousAssign parses "[(strength)] [#delay] lhs = rhs {, lhs = rhs} ;"
// (LRM 10.3.2), the leading "assign" already consumed by the caller.
func (p *parser) parseContinuousAssign() *ast.ContinuousAssign {
	n := &ast.ContinuousAssign{}
	if p.peek().Kind == token.KindLParen {
		n.DriveStrength = p.parseStrength(driveStrength)
	}
	if p.peek().Kind == token.KindHash {
		n.Delay = p.parseDelay3()
	}
	n.Assigns = p.parseAssignItems()
	p.expectSemi("10.3.2")
	return n
}

// parseAssignItems parses "lhs = rhs {, lhs = rhs}" without a terminator, as
// in a continuous assignment or a defparam (LRM 10.3.2, 23.10.1).
func (p *parser) parseAssignItems() []ast.Assign {
	var out []ast.Assign
	for {
		start := p.pos
		lhs := p.parseUnary()
		a := ast.Assign{Op: "=", LHS: lhs}
		if p.expectKind("10.3.2", token.KindAssign, "'=' in an assignment") {
			a.RHS = p.parseExpr()
		} else {
			a.RHS = p.emptyBad()
		}
		a.SetPos(p.spanFrom(start))
		out = append(out, a)
		if p.peek().Kind != token.KindComma {
			return out
		}
		p.advance()
	}
}

// parseAssertionItem parses an assertion statement at module scope (LRM 16.14),
// the cursor on its keyword or on a "label:" before it. Like the procedural
// items, its extent comes from skipProceduralConstruct and the tokens it
// consumed are parsed by the statement parser, with its errors held in
// p.suppressed for Parse to report.
func (p *parser) parseAssertionItem() ([]ast.Decl, bool) {
	start := p.pos
	if p.peek().Kind == token.KindIdent {
		p.advance() // label
		p.advance() // ':'
	}
	p.advance() // the assertion keyword
	errsBefore := len(p.errs)
	p.skipProceduralConstruct()
	sub := p.newSubParser(p.toks[start:p.pos])
	n := &ast.AssertionItem{Body: sub.parseStatement()}
	p.giveBackElse(sub, start, errsBefore)
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}
