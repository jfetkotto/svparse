package parser

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// A call argument is read as an expression first and, when a property
// operator or an edge keyword shows it is a property, sequence or event
// expression (LRM 16.8.1, A.2.10), read again from its start (parseArgOnce).
// Reading it again reads every argument nested in it again, and those may be
// read twice or three times themselves, so without help the cost of an
// argument is exponential in how deeply calls nest in it.
//
// The memo below keeps what reading each nested argument gave, by where it
// starts and the parser state it was read in, for as long as an enclosing
// argument is being read: a second reading of the same tokens in the same
// state is the same, so it is taken from the memo. Each argument is then read
// once for each state it is met in, and there are only a few of those (the
// first reading of an enclosing argument, and the property reading after it).
// Only an argument in which something was read again is kept: reading one
// again in which nothing was costs no more than reading it the first time,
// and most arguments are such, so the memo costs them nothing.
//
// The one thing the state leaves out is exprDepth, which differs between the
// readings (a property reading goes a level deeper). It changes what is read
// only past maxExprDepth, a guard for the stack that real code never meets,
// and there an argument met again is taken as it was first read: keyed by
// depth as well, the readings past the limit would again grow with the
// nesting, to seconds for 600 levels.

// argState is the part of the parser's state that can change how an argument
// is read, or that reading it can change. TestArgStateCoversParser keeps it
// in step with the parser's fields.
type argState struct {
	nextClockClause                     string
	parenCtx                            parenContext
	operandMinBP                        int
	starMark                            int
	starEvent                           preprocessor.Token
	seqOnly, sampledCall, eventOperand  bool
	closing                             string
	inRegion, defaultArgs               bool
	netType                             string
	stopTripleAnd, needQuest, bareChain bool
}

func (p *parser) argState() argState {
	return argState{
		nextClockClause: p.nextClockClause, parenCtx: p.parenCtx, operandMinBP: p.operandMinBP,
		starMark: p.starMark, starEvent: p.starEvent,
		seqOnly: p.seqOnly, sampledCall: p.sampledCall, eventOperand: p.eventOperand,
		closing: p.closing, inRegion: p.inRegion, defaultArgs: p.defaultArgs, netType: p.netType,
		stopTripleAnd: p.stopTripleAnd, needQuest: p.needQuest, bareChain: p.bareChain,
	}
}

func (p *parser) setArgState(s argState) {
	p.nextClockClause, p.parenCtx, p.operandMinBP = s.nextClockClause, s.parenCtx, s.operandMinBP
	p.starMark, p.starEvent = s.starMark, s.starEvent
	p.seqOnly, p.sampledCall, p.eventOperand = s.seqOnly, s.sampledCall, s.eventOperand
	p.closing, p.inRegion, p.defaultArgs, p.netType = s.closing, s.inRegion, s.defaultArgs, s.netType
	p.stopTripleAnd, p.needQuest, p.bareChain = s.stopTripleAnd, s.needQuest, s.bareChain
}

// zeroWidth is the most recent zero-width node spanFrom recorded.
type zeroWidth struct {
	set           bool
	at, line, col int
}

func (p *parser) zeroWidth() zeroWidth {
	return zeroWidth{p.zeroWidthSet, p.zeroWidthAt, p.zeroWidthLine, p.zeroWidthCol}
}

// argMemoOff turns the memo off, for a test to compare the trees made with it
// and without it. Only tests set it.
var argMemoOff bool

type argKey struct {
	pos       int
	maybeType bool
	// inProp and outerBP stand for the counters inProp and bpDepth, of which
	// only whether they are zero is ever asked.
	inProp, outerBP     bool
	stmtDepth, genDepth int
	// zw is the recorded zero-width node if it can widen a node that starts
	// at pos or after (see spanFrom), else nothing.
	zw    zeroWidth
	state argState
}

type argMemo struct {
	x     ast.Expr
	end   int
	errs  []Error
	soft  int
	state argState
	// zw is the zero-width node recorded at the end, if the reading recorded
	// one.
	zw    zeroWidth
	setZW bool
}

func (p *parser) argMemoKey(maybeType bool) argKey {
	k := argKey{
		pos: p.pos, maybeType: maybeType,
		inProp: p.inProp > 0, outerBP: p.bpDepth > 0,
		stmtDepth: p.stmtDepth, genDepth: p.genDepth,
		state: p.argState(),
	}
	if p.zeroWidthSet && p.zeroWidthAt >= p.pos {
		k.zw = p.zeroWidth()
	}
	return k
}

// parseArg parses one call argument (parseArgOnce), or takes it from the memo
// when the same tokens were read before in the same state.
func (p *parser) parseArg(maybeType bool) ast.Expr {
	if argMemoOff {
		return p.parseArgOnce(maybeType)
	}
	if p.argNest == 0 {
		// Nothing reads this argument again: only what is nested in it is
		// kept, while it is read.
		p.argNest++
		x := p.parseArgOnce(maybeType)
		p.argNest--
		clear(p.argMemo)
		return x
	}
	if k := p.peekAt(1).Kind; k == token.KindComma || k == token.KindRParen {
		// One token, the common case, costs no more to read again.
		return p.parseArgOnce(maybeType)
	}
	key := p.argMemoKey(maybeType)
	if m, ok := p.argMemo[key]; ok {
		p.replayArg(m)
		return m.x
	}

	errs, soft, suppressed := len(p.errs), p.soft, len(p.suppressed)
	stars, starAdds, zwSets, rereads := len(p.stars), p.starAdds, p.zeroWidthSets, p.argRereads
	depth := p.exprDepth
	p.argNest++
	x := p.parseArgOnce(maybeType)
	p.argNest--

	// Keep it only for an enclosing argument to find, and only when nothing
	// outside argState was read or changed: stars (whose handling reads
	// parenDepth), a sub-parser's suppressed errors, or errors before its own.
	switch {
	case p.argRereads == rereads, len(p.errs) < errs, len(p.suppressed) != suppressed,
		stars != 0 || len(p.stars) != 0 || p.starAdds != starAdds,
		p.exprDepth != depth, p.inProp > 0 != key.inProp, p.bpDepth > 0 != key.outerBP,
		p.stmtDepth != key.stmtDepth, p.genDepth != key.genDepth:
		return x
	}
	m := &argMemo{x: x, end: p.pos, errs: slices.Clone(p.errs[errs:]), soft: p.soft - soft, state: p.argState()}
	if p.zeroWidthSets != zwSets {
		m.zw, m.setZW = p.zeroWidth(), true
	}
	if p.argMemo == nil {
		p.argMemo = map[argKey]*argMemo{}
	}
	p.argMemo[key] = m
	return x
}

// replayArg does to the parser what reading the argument m holds did.
func (p *parser) replayArg(m *argMemo) {
	p.pos = m.end
	p.errs = append(p.errs, m.errs...)
	p.soft += m.soft
	p.setArgState(m.state)
	if m.setZW {
		p.zeroWidthSet, p.zeroWidthAt, p.zeroWidthLine, p.zeroWidthCol = m.zw.set, m.zw.at, m.zw.line, m.zw.col
		p.zeroWidthSets++
	}
}
