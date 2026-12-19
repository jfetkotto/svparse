package parser

import (
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// A clocking_event has no "@*" or "@(*)" form (LRM A.6.5), and which of
// property_expr (16.12) and sequence_expr (16.7) it leads decides the clause
// that states the rule. That is often known only after the event, from what
// the enclosing operand turns out to be, so such events wait in p.stars.

const starMessage = "a clocking event is \"@ name\" or \"@ (event expression)\", not \"@*\" or \"@(*)\""

// settleStars reports the stars from mark on against clause, which rules them.
func (p *parser) settleStars(mark int, clause string) {
	if mark < 0 || mark > len(p.stars) {
		return
	}
	for _, s := range p.stars[mark:] {
		p.errorf(s.at, clause, starMessage)
	}
	p.stars = p.stars[:mark]
}

// flushStars reports the stars still waiting at the end of a property or
// sequence expression against their default clause, and drops the others, whose
// rule is that of a place the parser cannot tell (an operand of "and" or "or"
// at property level).
func (p *parser) flushStars() {
	for _, s := range p.stars {
		if s.def != "" {
			p.errorf(s.at, s.def, starMessage)
		}
	}
	p.stars = p.stars[:0]
}

// addStar records a star of unknown rule.
func (p *parser) addStar(at preprocessor.Token, def string, lead bool) {
	p.stars = append(p.stars, starPending{at: at, def: def, lead: lead})
	p.starAdds++
}

// settleGroupStars decides the stars from mark on, met in a parenthesised
// group just closed, from what the group is. A group with match items or a
// repetition, or in a sequence_expr, is a sequence_expr (16.7), and so is one
// that is the left operand of |->, |=>, #-#, #=#, ##, intersect or within; one
// before until, iff or implies is a property_expr (16.12). A group that is all
// of an enclosing group's content is decided by that group. Otherwise the
// group is the operand of what precedes it, whose clause ctx has, and one that
// is an operand of and or or stays undecided.
func (p *parser) settleGroupStars(mark int, ctx parenContext, matched bool) {
	if next := p.peek().Kind; ctx.inherited && p.parenDepth > 1 && (next == token.KindRParen || next == token.KindComma) {
		return
	}
	left, infix := "", false
	if text, _, bp, _, ok := p.propInfix(); ok && bp >= ctx.minBP {
		left, infix = leftOperandClause[text], true
	}
	if matched || p.atRepeat() || p.seqOnly || left == "16.7" {
		p.settleStars(mark, "16.7")
		return
	}
	// What remains is for the events that lead the group itself.
	rest := append([]starPending(nil), p.stars[mark:]...)
	p.stars = p.stars[:mark]
	for _, s := range rest {
		if s.lead {
			s.lead = false
			clause, soft := ctx.clause, ctx.soft
			if infix {
				clause, soft = left, false
			}
			switch {
			case clause == "":
				s.def = ""
			case soft:
				s.def = clause
			default:
				p.errorf(s.at, clause, starMessage)
				continue
			}
		}
		p.stars = append(p.stars, s)
	}
}

// settleEventStars reports the stars from mark on: the clocking event at, which
// leads a whole implication, a property_expr (16.12), and the others, in the
// sequence_expr left of the operator (16.7).
func (p *parser) settleEventStars(mark int, at preprocessor.Token) {
	if mark < 0 || mark > len(p.stars) {
		return
	}
	for _, s := range p.stars[mark:] {
		clause := "16.7"
		if s.at == at {
			clause = "16.12"
		}
		p.errorf(s.at, clause, starMessage)
	}
	p.stars = p.stars[:mark]
}

// settleStarsExcept reports the stars from mark on against clause, except the
// one at keep, which stays pending.
func (p *parser) settleStarsExcept(mark int, keep preprocessor.Token, clause string) {
	if mark < 0 || mark > len(p.stars) {
		return
	}
	rest := append([]starPending(nil), p.stars[mark:]...)
	p.stars = p.stars[:mark]
	for _, s := range rest {
		if s.at == keep {
			p.stars = append(p.stars, s)
			continue
		}
		p.errorf(s.at, clause, starMessage)
	}
}

// settleEventStar reports the pending star at at, if it still waits, against
// clause.
func (p *parser) settleEventStar(at preprocessor.Token, clause string) {
	for i, s := range p.stars {
		if s.at == at {
			p.stars = append(p.stars[:i], p.stars[i+1:]...)
			p.errorf(at, clause, starMessage)
			return
		}
	}
}
