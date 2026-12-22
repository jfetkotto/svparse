package parser

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// Binding powers of the property and sequence operators, lowest to highest
// (LRM table 16-1). The boolean leaves are ordinary expressions, parsed by
// parseExpr; these operators are all keywords or tokens parseExpr stops at.
const (
	pbpLowest     = iota
	pbpImpl       = 2  // |-> |=> #-# #=#   (right)
	pbpUntil      = 3  // until s_until until_with s_until_with implies (right)
	pbpIff        = 4  // iff (right)
	pbpOr         = 5  // or
	pbpAnd        = 6  // and
	pbpNot        = 7  // operand level of not and nexttime
	pbpIntersect  = 8  // intersect
	pbpWithin     = 9  // within
	pbpThroughout = 10 // throughout (right)
	pbpDelay      = 11 // ##
)

// propInfix reports the property or sequence binary operator under the cursor:
// its text, how many tokens it spans, its binding power and associativity.
func (p *parser) propInfix() (text string, n, bp int, right, ok bool) {
	tok := p.peek()
	switch tok.Kind {
	case token.KindImplies, token.KindImpliesNext:
		return tok.Text, 1, pbpImpl, true, true
	case token.KindHashHash:
		return "##", 1, pbpDelay, false, true
	case token.KindHash:
		// "#-#" and "#=#" (LRM 16.12.11) lex as three tokens.
		mid, last := p.peekAt(1), p.peekAt(2)
		if last.Kind == token.KindHash && (mid.Kind == token.KindSub || mid.Kind == token.KindAssign) &&
			mid.Line == tok.Line && mid.Character == tok.Character+1 {
			return "#" + mid.Text + "#", 3, pbpImpl, true, true
		}
	case token.KindKeyword:
		switch tok.Text {
		case "until", "s_until", "until_with", "s_until_with", "implies":
			return tok.Text, 1, pbpUntil, true, true
		case "iff":
			return tok.Text, 1, pbpIff, true, true
		case "or":
			return tok.Text, 1, pbpOr, false, true
		case "and":
			return tok.Text, 1, pbpAnd, false, true
		case "intersect":
			return tok.Text, 1, pbpIntersect, false, true
		case "within":
			return tok.Text, 1, pbpWithin, false, true
		case "throughout":
			return tok.Text, 1, pbpThroughout, true, true
		}
	}
	return "", 0, 0, false, false
}

// parsePropExpr parses a property or sequence expression (LRM 16.12, 16.7),
// including a leading clocking event or "disable iff". Inside it, a
// parenthesised group is itself a property expression, which is what lets
// "(a ##1 b)[*2]" and "(seq, x = 1)" parse.
func (p *parser) parsePropExpr() ast.Expr {
	p.inProp++
	defer func() { p.inProp-- }()
	return p.parsePropBP(pbpLowest)
}

func (p *parser) parsePropBP(minBP int) ast.Expr {
	start := p.pos
	if !p.enterExpr() {
		return p.tooDeep()
	}
	defer p.leaveExpr()
	p.bpDepth++
	defer func() {
		if p.bpDepth--; p.bpDepth == 0 {
			p.flushStars()
		}
	}()

	mark := len(p.stars)
	var event *preprocessor.Token // the star that is the clocking event leading this operand, if any
	eventClause := ""             // the clause for it if no implication follows, once decided
	if p.starMark > 0 {
		ev := p.starEvent
		event, mark, p.starMark = &ev, p.starMark-1, 0
	}
	p.operandMinBP = minBP
	lhs := p.parsePropOperand()
	for {
		text, n, bp, right, ok := p.propInfix()
		if !ok || bp < minBP {
			if event != nil && eventClause != "" {
				// Nothing made the event lead an implication: it leads a
				// sequence_expr or a property_expr as its left side shows.
				p.settleEventStar(*event, eventClause)
			}
			return lhs
		}
		if c := leftOperandClause[text]; c != "" {
			// What is left of the operator is a sequence_expr or a
			// property_expr, whatever is in it. A clocking event leading the
			// operand is not part of that left side when the operator is an
			// implication or a followed-by: it clocks the whole property
			// (16.13.3), so it leads a property_expr.
			switch {
			case event != nil && implicationOps[text]:
				p.settleEventStars(mark, *event)
				event = nil
			case event != nil:
				// The event's own star waits: an implication after this
				// operator still makes it lead a property_expr.
				p.settleStarsExcept(mark, *event, c)
				eventClause = c
			default:
				p.settleStars(mark, c)
			}
		}
		saved := p.seqOnly
		if text == "##" {
			p.advance()
			d := &ast.SeqDelay{X: lhs}
			d.Min, d.Max, d.Sugar = p.parseDelayBound()
			p.seqOnly = true // ## joins sequence_exprs
			d.Y = p.parsePropBP(pbpDelay + 1)
			p.seqOnly = saved
			lhs = finish(p, start, d)
			continue
		}
		for i := 0; i < n; i++ {
			p.advance()
		}
		next := bp + 1
		if right {
			next = bp
		}
		c := propertyOnlyRHS[text]
		if c != "" {
			p.nextClockClause = c
		}
		p.seqOnly = saved || c == "16.7" // the right side of intersect, within, throughout
		rhs := p.parsePropBP(next)
		p.seqOnly = saved
		lhs = finish(p, start, &ast.Binary{Op: text, X: lhs, Y: rhs})
	}
}

// parseDelayBound parses what follows "##": "N", "(expr)", "[lo:hi]", "[*]"
// or "[+]". It returns the bounds and the sugar form.
func (p *parser) parseDelayBound() (min, max ast.Expr, sugar string) {
	if p.peek().Kind != token.KindLBrack {
		return p.parsePrimary(), nil, ""
	}
	p.advance() // '['
	switch p.peek().Kind {
	case token.KindMul:
		p.advance()
		sugar = "*"
	case token.KindAdd:
		p.advance()
		sugar = "+"
	default:
		min = p.parseExpr()
		if p.peek().Kind == token.KindColon {
			p.advance()
			max = p.parseExpr()
		}
	}
	p.expectKind("16.7", token.KindRBrack, "']' to close the cycle delay")
	return min, max, sugar
}

// atRepeat reports whether the cursor is on the "[" of a sequence repetition,
// "[*", "[+]", "[->" or "[=" (LRM 16.9.2).
func (p *parser) atRepeat() bool {
	if p.peek().Kind != token.KindLBrack {
		return false
	}
	switch p.peekAt(1).Kind {
	case token.KindMul, token.KindArrow, token.KindAssign:
		return true
	case token.KindAdd:
		return p.peekAt(2).Kind == token.KindRBrack
	}
	return false
}

// parseRepeat parses one repetition suffix applied to x.
func (p *parser) parseRepeat(x ast.Expr, start int) ast.Expr {
	p.advance() // '['
	n := &ast.SeqRepeat{X: x}
	switch tok := p.advance(); tok.Kind {
	case token.KindMul:
		n.Kind = "*"
		if p.peek().Kind == token.KindRBrack {
			n.Sugar = "*"
		}
	case token.KindAdd:
		n.Kind, n.Sugar = "*", "+"
	case token.KindArrow:
		n.Kind = "->"
	default:
		n.Kind = "="
	}
	if n.Sugar == "" {
		n.Min = p.parseExpr()
		if p.peek().Kind == token.KindColon {
			p.advance()
			n.Max = p.parseExpr()
		}
	}
	p.expectKind("16.9.2", token.KindRBrack, "']' to close the repetition")
	return finish(p, start, n)
}

// parsePropOperand parses one operand: a prefix form, or a boolean or
// parenthesised leaf followed by any repetitions.
func (p *parser) parsePropOperand() ast.Expr {
	start := p.pos
	tok := p.peek()
	clause := p.nextClockClause // for this operand only
	p.nextClockClause = ""
	switch {
	case tok.Kind == token.KindAt:
		lead, soft := strings.HasPrefix(clause, "?"), strings.HasPrefix(strings.TrimPrefix(clause, "?"), "~")
		clause = strings.TrimLeft(clause, "?~")
		ctl := p.parseTimingControl()
		starIdx := -1
		if ctl.Star {
			switch {
			case p.seqOnly && (lead || soft || clause == ""):
				p.errorf(tok, "16.7", starMessage) // only a sequence_expr is possible here
			case clause != "" && !lead && !soft:
				p.errorf(tok, clause, starMessage)
			default:
				def := ""
				if soft {
					def = clause
				}
				starIdx = len(p.stars)
				p.addStar(tok, def, lead)
			}
		}
		// What follows a clocking event is a property_expr or a sequence_expr
		// ("clocking_event property_expr", "clocking_event sequence_expr"),
		// 16.12 unless the context is a sequence_expr.
		p.nextClockClause = "~16.12"
		if p.seqOnly {
			p.nextClockClause = "16.7"
		}
		p.starEvent = tok
		p.starMark = starIdx + 1 // the event is part of the left operand of what follows
		return finish(p, start, &ast.ClockedProp{Event: ctl, X: p.parsePropBP(pbpLowest)})
	case tok.Kind == token.KindHashHash:
		p.advance()
		d := &ast.SeqDelay{}
		d.Min, d.Max, d.Sugar = p.parseDelayBound()
		saved := p.seqOnly
		p.seqOnly = true
		d.Y = p.parsePropBP(pbpDelay + 1)
		p.seqOnly = saved
		return finish(p, start, d)
	case p.eventOperand && tok.Kind == token.KindKeyword && (tok.Text == "posedge" || tok.Text == "negedge" || tok.Text == "edge"):
		// "s((x iff y) or negedge clk)": an event_expression actual argument whose
		// first term is not an edge (LRM 16.8.1), held as the call args hold one.
		ctl := &ast.TimingControl{Events: []ast.EventTerm{p.parseEventTerm()}}
		return finish(p, start, &ast.ClockedProp{Event: finishStmt(p, start, ctl)})
	case tok.Kind == token.KindKeyword:
		if e := p.parsePropKeyword(start, tok.Text); e != nil {
			return e
		}
	}
	// A boolean term of a sequence is an expression_or_dist (LRM 16.7, Annex
	// A.2.10), so "req dist {0 := 40, 1 := 60}" may end it.
	if tok.Kind == token.KindLParen {
		inherited := strings.HasPrefix(clause, "?")
		clause = strings.TrimPrefix(clause, "?")
		p.parenCtx.soft = strings.HasPrefix(clause, "~")
		p.parenCtx.clause = strings.TrimPrefix(clause, "~") // for parseParen
		p.parenCtx.inherited = inherited
		p.parenCtx.minBP = p.operandMinBP
	}
	e := p.withDist(p.parseExpr(), start)
	p.parenCtx.clause, p.parenCtx.soft, p.parenCtx.inherited = "", false, false
	for p.atRepeat() {
		e = p.parseRepeat(e, start)
	}
	return e
}

// implicationOps are the operators whose left side is a sequence_expr but which
// a clocking event before it leads as a whole (LRM 16.13.3).
var implicationOps = map[string]bool{"|->": true, "|=>": true, "#-#": true, "#=#": true}

// leftOperandClause gives, for the operators whose left operand is certainly a
// sequence_expr (16.7) or a property_expr (16.12), the clause of a clocking
// event leading a parenthesised group before them.
var leftOperandClause = map[string]string{
	"|->": "16.7", "|=>": "16.7", "#-#": "16.7", "#=#": "16.7", "##": "16.7", "intersect": "16.7", "within": "16.7",
	"until": "16.12", "s_until": "16.12", "until_with": "16.12", "s_until_with": "16.12", "iff": "16.12", "implies": "16.12",
}

// propertyOnlyRHS gives, for the operators whose right operand is certainly a
// property_expr (LRM 16.12) or certainly a sequence_expr (16.7), the clause of
// a clocking event leading it ("clocking_event property_expr" or
// "clocking_event sequence_expr"). "and" and "or" take either a property or a
// sequence, so they are not here.
var propertyOnlyRHS = map[string]string{
	"|->": "16.12", "|=>": "16.12", "#-#": "16.12", "#=#": "16.12", "implies": "16.12",
	"until": "16.12", "s_until": "16.12", "until_with": "16.12", "s_until_with": "16.12", "iff": "16.12",
	// A sequence_expr alone, so its clocking event is "clocking_event sequence_expr".
	"intersect": "16.7", "within": "16.7", "throughout": "16.7",
}

// parsePropKeyword parses the property forms introduced by a keyword, or
// returns nil if the keyword begins an ordinary expression.
func (p *parser) parsePropKeyword(start int, kw string) ast.Expr {
	switch kw {
	case "disable":
		if p.peekAt(1).Text != "iff" {
			return nil
		}
		p.advance()
		p.advance()
		cond := p.parseParenCond()
		p.nextClockClause = "16.12" // property_spec: disable iff (...) property_expr
		if p.seqOnly {
			p.nextClockClause = "16.7" // cover sequence ( ... disable iff (...) sequence_expr )
		}
		return finish(p, start, &ast.DisableIff{Cond: cond, X: p.parsePropBP(pbpLowest)})
	case "not":
		p.advance()
		p.nextClockClause = "16.12" // not property_expr
		return finish(p, start, &ast.PropPrefix{Op: kw, X: p.parsePropBP(pbpNot)})
	case "nexttime", "s_nexttime":
		p.advance()
		n := &ast.PropPrefix{Op: kw}
		if p.peek().Kind == token.KindLBrack {
			p.advance()
			n.Arg = p.parseExpr()
			p.expectKind("16.12", token.KindRBrack, "']'")
		}
		p.nextClockClause = "16.12" // nexttime property_expr
		n.X = p.parsePropBP(pbpNot)
		return finish(p, start, n)
	case "always", "s_always", "eventually", "s_eventually":
		p.advance()
		n := &ast.PropPrefix{Op: kw}
		if p.peek().Kind == token.KindLBrack {
			p.advance()
			n.Arg = p.parseExpr()
			if p.peek().Kind == token.KindColon {
				p.advance()
				n.Max = p.parseExpr()
				n.Range = true
			}
			p.expectKind("16.12", token.KindRBrack, "']'")
		}
		p.nextClockClause = "16.12" // always, eventually and s_ forms: property_expr
		n.X = p.parsePropBP(pbpImpl)
		return finish(p, start, n)
	case "accept_on", "reject_on", "sync_accept_on", "sync_reject_on":
		p.advance()
		n := &ast.PropPrefix{Op: kw, Arg: p.parseParenCond()}
		p.nextClockClause = "16.12" // accept_on (...) property_expr
		n.X = p.parsePropBP(pbpImpl)
		return finish(p, start, n)
	case "strong", "weak", "first_match":
		if p.peekAt(1).Kind != token.KindLParen {
			return nil
		}
		p.advance()
		p.advance() // '('
		savedSeq := p.seqOnly
		p.seqOnly = true // strong, weak and first_match take a sequence_expr
		n := &ast.PropPrefix{Op: kw, X: p.parsePropBP(pbpLowest)}
		p.seqOnly = savedSeq
		if kw == "first_match" {
			for p.peek().Kind == token.KindComma {
				p.advance()
				n.Items = append(n.Items, p.parseMatchItem())
			}
		}
		p.expectKind("16.12", token.KindRParen, "')'")
		e := ast.Expr(finish(p, start, n))
		for p.atRepeat() {
			e = p.parseRepeat(e, start)
		}
		return e
	case "if":
		p.advance()
		n := &ast.PropIf{Cond: p.parseParenCond()}
		p.nextClockClause = "16.12" // if (...) property_expr [ else property_expr ]
		n.Then = p.parsePropBP(pbpLowest)
		if tok := p.peek(); tok.Kind == token.KindKeyword && tok.Text == "else" {
			p.advance()
			p.nextClockClause = "16.12"
			n.Else = p.parsePropBP(pbpLowest)
		}
		return finish(p, start, n)
	case "case":
		return p.parsePropCase(start)
	}
	return nil
}

// parseMatchItem parses one sequence match item (LRM 16.10): an assignment, an
// increment or a call.
func (p *parser) parseMatchItem() ast.Expr {
	start := p.pos
	lhs := p.parseUnary()
	if op := p.peek(); isAssignOp(op.Kind) {
		p.advance()
		return finish(p, start, &ast.AssignExpr{Op: op.Text, LHS: lhs, RHS: p.parseExpr()})
	}
	return lhs
}

// parsePropCase parses "case (e) item {, item}: prop; ... default: prop; endcase".
func (p *parser) parsePropCase(start int) ast.Expr {
	p.advance() // "case"
	n := &ast.PropCase{Expr: p.parseParenCond()}
	for {
		tok := p.peek()
		switch {
		case tok.Kind == token.KindKeyword && tok.Text == "endcase":
			p.advance()
			return finish(p, start, n)
		case tok.Kind == token.KindEOF:
			p.errorf(tok, "16.12.16", "unterminated property case, expected endcase")
			return finish(p, start, n)
		case isStmtStop(tok):
			p.errorf(tok, "16.12.16", "expected endcase before %q", tok.Text)
			return finish(p, start, n)
		}
		itemStart := p.pos
		item := ast.PropCaseItem{}
		if tok.Kind == token.KindKeyword && tok.Text == "default" {
			item.Default = true
			p.advance()
			if p.peek().Kind == token.KindColon {
				p.advance()
			}
		} else {
			item.Exprs = append(item.Exprs, p.parseExpr())
			for p.peek().Kind == token.KindComma {
				p.advance()
				item.Exprs = append(item.Exprs, p.parseExpr())
			}
			p.expectKind("16.12.16", token.KindColon, "':' after the case item")
		}
		p.nextClockClause = "16.12" // property_case_item: ... : property_expr ;
		item.Body = p.parsePropBP(pbpLowest)
		if p.peek().Kind == token.KindSemi {
			p.advance()
		}
		item.Position = p.spanFrom(itemStart)
		n.Items = append(n.Items, item)
		if p.pos == itemStart {
			p.advance() // never stand still
		}
	}
}

// parsePropertyDecl parses "property name [(ports)]; locals expr [;]
// endproperty" (LRM 16.12) and parseSequenceDecl its sequence counterpart
// (LRM 16.8); the cursor is on the keyword.
//
// Where the body ends is found by skipToKeyword, so recovery does not depend
// on the property grammar; the tokens it consumed are then parsed by a
// bounded sub-parser whose errors are kept in p.suppressed and reported by
// Parse.
func (p *parser) parsePropertyDecl() (ast.Decl, bool) {
	name, ports, decls, body, end, ok := p.parseAssertionDecl("endproperty")
	if !ok {
		return nil, false
	}
	n := &ast.PropertyDecl{Name: name.Text, Ports: ports, Decls: decls, Body: body}
	n.Position = p.namePosition(name)
	n.EndLine, n.EndCharacter = end.Line, end.Character
	return n, true
}

func (p *parser) parseSequenceDecl() (ast.Decl, bool) {
	name, ports, decls, body, end, ok := p.parseAssertionDecl("endsequence")
	if !ok {
		return nil, false
	}
	n := &ast.SequenceDecl{Name: name.Text, Ports: ports, Decls: decls, Body: body}
	n.Position = p.namePosition(name)
	n.EndLine, n.EndCharacter = end.Line, end.Character
	return n, true
}

func (p *parser) parseAssertionDecl(endKeyword string) (name preprocessor.Token, ports []ast.Arg, decls []ast.Decl, body ast.Expr, end preprocessor.Token, ok bool) {
	p.advance() // "property"/"sequence"
	name, ok = p.expectIdent("16.8, 16.12")
	if !ok {
		return
	}
	if p.peek().Kind == token.KindLParen {
		ports = p.parseAssertionPorts(p.parenGroup())
	}
	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "16.8, 16.12", "expected ';' after the %s header", endKeyword[len("end"):])
	}
	bodyStart := p.pos
	p.skipToKeyword(endKeyword, nil)
	toks := p.toks[bodyStart:p.pos]
	if n := len(toks); n > 0 && toks[n-1].Kind == token.KindKeyword && toks[n-1].Text == endKeyword {
		end = toks[n-1]
		toks = toks[:n-1]
	}
	p.skipEndLabel(name.Text)

	sub := p.newSubParser(toks)
	for sub.peek().Kind != token.KindEOF && sub.atBlockDeclaration() {
		decls = append(decls, sub.parseBlockDeclaration()...)
	}
	if sub.peek().Kind != token.KindEOF {
		if endKeyword == "endsequence" {
			// sequence_expr ::= ... | clocking_event sequence_expr
			sub.seqOnly = true
			sub.nextClockClause = "16.7"
		} else {
			sub.nextClockClause = "16.12" // property_spec ::= [ clocking_event ] ...
		}
		body = sub.parsePropExpr()
		if sub.peek().Kind == token.KindSemi {
			sub.advance()
		}
		if tok := sub.peek(); tok.Kind != token.KindEOF {
			sub.errorf(tok, "16.8, 16.12", "unexpected %s after the %s body", describeTok(tok), endKeyword[len("end"):])
		}
	}
	p.suppressed = append(p.suppressed, sub.allErrors()...)
	return name, ports, decls, body, end, true
}

// parseAssertionPorts parses the formal arguments of a property or sequence:
// "[local [direction]] [sequence|property|untyped|type] name [= default]".
func (p *parser) parseAssertionPorts(toks []preprocessor.Token) []ast.Arg {
	var out []ast.Arg
	// A port item that is a name alone is a local variable argument when the
	// nearest one before it with a type written was (LRM 16.8.2).
	prevLocal := false
	groups := splitTop(toks, token.KindComma)
	for i, group := range groups {
		if len(group) == 0 {
			// "()" is a list of none; an empty place in a longer one is not.
			if len(groups) > 1 {
				p.errorf(toks[min(i, len(toks)-1)], "16.8", "empty entry in the port list")
			}
			continue
		}
		var typeName string
		local := false
		rest := make([]preprocessor.Token, 0, len(group))
		for i, t := range group {
			if t.Kind == token.KindKeyword {
				switch {
				case t.Text == "local" && i == 0:
					local = true
					continue
				case (t.Text == "sequence" || t.Text == "property" || t.Text == "untyped") && typeName == "":
					typeName = t.Text
					continue
				}
			}
			rest = append(rest, t)
		}
		if typeName != "" && len(rest) >= 2 && rest[0].Kind == token.KindIdent && rest[1].Kind == token.KindIdent {
			p.errorf(rest[1], "16.8", "expected ','")
		}
		arg, ok := p.parseArgEntry(rest, false)
		if !ok {
			// A malformed item still ends what the items before it pass on:
			// a later name alone inherits only what this one wrote.
			prevLocal = local
			continue
		}
		if typeName != "" {
			arg.Type.Name = typeName
		}
		if !local && typeName == "" && nameOnly(rest) {
			local = prevLocal
		} else {
			prevLocal = local
		}
		arg.Local = local
		out = append(out, arg)
	}
	return out
}

// nameOnly reports whether the tokens of a port item, past any "local" and
// formal type keyword, are a name alone, "name {variable_dimension} [=
// actual]": no type and no direction written (LRM 16.8.2, A.2.10).
func nameOnly(rest []preprocessor.Token) bool {
	if len(rest) == 0 || rest[0].Kind != token.KindIdent {
		return false
	}
	i := 1
	for i < len(rest) && rest[i].Kind == token.KindLBrack {
		depth := 0
		for ; i < len(rest); i++ {
			switch rest[i].Kind {
			case token.KindLBrack:
				depth++
			case token.KindRBrack:
				depth--
			}
			if depth == 0 {
				break
			}
		}
		if depth != 0 {
			return false
		}
		i++
	}
	return i == len(rest) || rest[i].Kind == token.KindAssign
}

// parseConcurrentAssert parses "assert|assume|cover|restrict property|sequence
// (spec) [action]" (LRM 16.14) and "expect (spec) [stmt] [else stmt]" (LRM
// 16.17), the cursor on the first keyword.
func (p *parser) parseConcurrentAssert(start int) ast.Stmt {
	n := &ast.ConcurrentAssert{Kind: p.advance().Text}
	if n.Kind != "expect" {
		n.Sequence = p.peek().Text == "sequence"
		p.advance() // "property"/"sequence"
	}
	if p.expectKind("16.14", token.KindLParen, "'('") {
		savedSeq := p.seqOnly
		p.nextClockClause = "16.12" // property_spec ::= [ clocking_event ] ...
		if n.Sequence && n.Kind == "cover" {
			// cover sequence ( [ clocking_event ] ... ) is 16.14, and what
			// follows is a sequence_expr alone.
			p.nextClockClause = "16.14"
			p.seqOnly = true
		}
		n.Spec = p.parsePropExpr()
		p.nextClockClause, p.seqOnly = "", savedSeq
		p.expectKind("16.14", token.KindRParen, "')'")
	} else {
		n.Spec = p.emptyBad()
	}
	if n.Kind == "restrict" {
		p.expectSemi("16.14")
		return finishStmt(p, start, n)
	}
	if tok := p.peek(); !(tok.Kind == token.KindKeyword && tok.Text == "else") {
		n.Then = p.parseStatement()
	}
	if tok := p.peek(); tok.Kind == token.KindKeyword && tok.Text == "else" && n.Kind != "cover" {
		p.advance()
		n.Else = p.parseStatement()
	}
	return finishStmt(p, start, n)
}
