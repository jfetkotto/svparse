// Package parser implements an error-tolerant recursive-descent parser for
// SystemVerilog (IEEE 1800-2023, Annex A), producing an svparse/ast tree
// from a token stream. Error-tolerant means what it does throughout
// svparse: a malformed construct is recorded and recovery happens at the
// smallest enclosing unit (see recover.go), never fatal -- a language
// server has to make sense of source that's broken mid-edit far more often
// than a batch tool does.
//
// The grammar covers declarations (ports, nets and variables, parameters,
// typedefs, subroutines, classes, containers, instantiations, gates and
// UDPs), expressions (ParseExpr), statements (ParseStmt), procedural and
// generate constructs, assertions, constraints and covergroups.
//
// A construct's extent is found first by a balanced-token scan (the skip*
// helpers), which is what keeps recovery local: an unclosed block cannot
// swallow the rest of the file. The tokens inside that extent are then
// parsed by a bounded sub-parser that cannot read past it. Errors found
// there are collected and reported by Parse after the declaration errors.
// Expression spans of declarations are captured the same way and parsed by
// fillExprs at the end of Parse.
package parser

import (
	"fmt"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// Error is a non-fatal problem noticed while parsing. Parse never stops
// or panics because of one.
type Error struct {
	File      string
	Line      int
	Character int
	Message   string
	// Clause is the IEEE 1800-2023 clause that states the rule, "" for none.
	Clause string
}

type parser struct {
	// nextClockClause is the clause that states the rule for a clocking event
	// at the start of the next sequence or property operand, set by what
	// precedes it: the spec of an assertion or declaration (16.12, 16.7 for a
	// sequence, 16.14 for "cover sequence") or a cycle delay (16.7, a
	// sequence_expr). It is used up by that operand. Empty means the event is
	// not one whose rule is known here, so it is not reported.
	nextClockClause string
	// parenCtx is handed by parsePropOperand to the parseParen of the group a
	// "(" begins: the clause that rules a clocking event leading the group
	// from its context (soft when only a default), whether that came from the
	// enclosing group's start (inherited), and the binding power the operand
	// is read at.
	parenCtx parenContext
	// operandMinBP is the minBP of the parsePropBP reading the next operand.
	operandMinBP int
	// parenDepth counts the groups parseParen is inside in a property.
	parenDepth int
	// stars holds the clocking events "@*" and "@(*)" met in a property or
	// sequence whose rule is not known yet: they are reported, with the clause
	// of the rule, when what they are an operand of is known (see starPending).
	stars []starPending
	// starMark, when positive, is one more than where the next parsePropBP
	// starts counting stars as part of its left operand: the "@" it is the
	// operand of.
	starMark int
	// starEvent is the event "@" that starMark counts from.
	starEvent preprocessor.Token
	// bpDepth counts the parsePropBP calls in progress.
	bpDepth int
	// seqOnly is set while a sequence_expr alone is read (a sequence
	// declaration, "cover sequence"), where every clocking event is 16.7.
	seqOnly bool
	// sampledCall is set while the arguments of a sampled value function are
	// read, whose last may be a clocking_event (LRM 16.9.3). A clocking event
	// as the argument of any other call or instance is not reported by the
	// parser, which cannot tell a function from a sequence or a module from a
	// checker.
	sampledCall bool
	// eventOperand lets an edge term ("negedge clk") stand as an operand of the
	// property expression being read: it is an argument, which may be an
	// event_expression (LRM 16.8.1), and nowhere else is such a term legal.
	eventOperand bool
	// expansions holds the Expansion made for each macro use, by the token
	// of its name (see expansionOf).
	expansions map[*preprocessor.Token]*ast.Expansion
	// closing is the name that the body about to be parsed may repeat after
	// its closing keyword.
	closing string
	// inRegion is set inside "generate ... endgenerate".
	inRegion bool
	// defaultArgs is set by parseArgList when it meets "default".
	defaultArgs bool
	// netType is the net type last read before a data type.
	netType string

	toks []preprocessor.Token
	pos  int
	errs []Error
	// soft counts the errors of errs raised by softErrorf: the construct was
	// read whole all the same, so the tree is what was written.
	soft int

	// fallback positions eofToken when toks is empty -- see newSubParser.
	fallback preprocessor.Token

	// exprDepth is the current expression-recursion depth, bounded by
	// maxExprDepth -- see expr.go.
	exprDepth int

	// argMemo holds the call arguments read inside the argument being read,
	// argNest deep, so that reading it again does not read them again (see
	// argmemo.go). argRereads counts the arguments read again.
	argMemo    map[argKey]*argMemo
	argNest    int
	argRereads int
	// starAdds counts the stars added to stars, and zeroWidthSets the
	// zero-width nodes recorded, for the argument memo to tell whether
	// reading an argument met any.
	starAdds, zeroWidthSets int

	// stmtDepth is the current statement nesting depth, bounded by
	// maxStmtDepth -- see stmt.go.
	stmtDepth int

	// stopTripleAnd makes expressions end before "&&&", which separates a
	// pattern from its guard -- see pattern.go.
	stopTripleAnd bool

	// needQuest is set in the then-branch of a conditional, where a "&&&"
	// chain is only part of an expression when a '?' follows it -- see
	// parseCondRest.
	needQuest bool

	// bareChain is set while an if condition is read, the one place a "&&&"
	// chain with a "matches" clause needs no '?' after it -- see parseIfCond.
	bareChain bool

	// genDepth is the current generate nesting depth, bounded by
	// maxGenDepth -- see generate.go.
	genDepth int

	// inProp is positive while a property or sequence expression is being
	// parsed, which changes how a parenthesised group is read -- see sva.go.
	inProp int

	// suppressed holds errors found while parsing the contents of a
	// construct whose extent the declaration parser found without looking
	// inside: the body of a function or task, a procedural item, a
	// generate header and so on. They are kept apart from errs so the
	// extent scan's own errors are unaffected, and Parse reports them after
	// the declaration errors (see reported).
	suppressed []Error

	// zeroWidth* remember the most recent zero-width expression node (a
	// placeholder for something missing) so enclosing spans can widen to
	// contain it -- see spanFrom.
	zeroWidthSet                bool
	zeroWidthAt                 int // token index it was created at
	zeroWidthLine, zeroWidthCol int
	// opens pairs each ")" with its "(" (see openParen); nil until asked.
	opens []int32
}

// Parse parses toks. preprocessor.Token is the canonical input -- not
// token.Token -- so AST node positions can carry real file attribution
// (an included declaration's true file) without the parser needing to
// know anything about how the tokens got there.
//
// toks need not end with a token.KindEOF sentinel: lexer.Lex's own
// output always does, but preprocessor.Preprocess's does not (its EOF
// sentinels are internal boundary markers between pushed sources --
// files, macro expansions, includes -- stripped from the merged output
// by design, not a producer bug). peekAt synthesizes an EOF token past
// the end of whatever toks it's given rather than trusting an invariant
// that only sometimes holds -- past a genuine end of input should
// always look the same to the parser regardless of which producer built
// toks.
//
// Names and other texts in the returned tree are the tokens' Text strings,
// so they share the source the tokens were lexed from: a tree, or any one
// name taken from it, keeps that whole source alive. A caller that keeps a
// name longer than the tree (in a cross-file index, say) should
// strings.Clone it.
func Parse(path string, toks []preprocessor.Token) (*ast.File, []Error) {
	toks, unclosed := closeUnbalanced(splitSpacedStar(toks))
	p := &parser{toks: toks, errs: unclosed, expansions: map[*preprocessor.Token]*ast.Expansion{}}
	f := &ast.File{Path: path}
	for i := range p.toks {
		if t := &p.toks[i]; t.Joined && t.Kind == token.KindIdent {
			f.Joined = append(f.Joined, ast.JoinedName{Position: p.namePosition(*t), Name: t.Text})
		}
	}
	f.Decls, _, _ = p.parseBody("")
	ownTypes(f)
	p.suppressed = append(p.suppressed, fillExprs(f)...)
	return f, p.reported()
}

// reported returns the parse errors: the declaration errors, then those
// found inside bodies, procedural items and other constructs parsed after
// their extent was found (LRM Annex A.6, A.8). An error seen by both the
// extent scan and the sub-parser is reported once.
func (p *parser) reported() []Error {
	if len(p.suppressed) == 0 {
		return p.errs
	}
	all := make([]Error, 0, len(p.errs)+len(p.suppressed))
	seen := make(map[Error]bool, cap(all))
	for _, e := range append(append(all, p.errs...), p.suppressed...) {
		if !seen[e] {
			seen[e] = true
			all = append(all, e)
		}
	}
	return all
}

// ParseTokens is a convenience entry point for callers that skip
// preprocessing entirely: it wraps each token with File set and no
// macro attribution, then delegates to Parse. Its tree shares the tokens'
// source as Parse's does.
func ParseTokens(path string, toks []token.Token) (*ast.File, []Error) {
	pptoks := make([]preprocessor.Token, len(toks))
	for i, t := range toks {
		pptoks[i] = preprocessor.Token{Token: t, File: path}
	}
	return Parse(path, pptoks)
}

// peek returns the current token without consuming it.
func (p *parser) peek() preprocessor.Token {
	return p.peekAt(0)
}

// peekAt returns the token offset positions ahead of the cursor without
// consuming anything. Past the end of toks (however that end is
// reached -- toks may or may not itself end with a KindEOF token, see
// Parse's doc comment), it always returns a synthetic KindEOF rather
// than clamping to whatever the last real token happens to be: clamping
// would let a caller mistake "ran off the end" for "found another real
// token here," which would cause an infinite loop when
// preprocessor.Preprocess's EOF-less output left the cursor parked on a
// real keyword token forever instead of ever reaching a recognizable
// end of input.
func (p *parser) peekAt(offset int) preprocessor.Token {
	idx := p.pos + offset
	if idx < 0 || idx >= len(p.toks) {
		return p.eofToken()
	}
	return p.toks[idx]
}

// eofToken synthesizes an end-of-input marker positioned just after the
// last real token in toks (so an "unexpected end of input" error points
// somewhere sensible), falling back to the position a sub-parser was
// created at when toks is empty -- see newSubParser.
func (p *parser) eofToken() preprocessor.Token {
	if len(p.toks) == 0 {
		return preprocessor.Token{
			Token: token.Token{Kind: token.KindEOF, Line: p.fallback.Line, Character: p.fallback.Character},
			File:  p.fallback.File,
		}
	}
	last := p.toks[len(p.toks)-1]
	endLine, endChar := last.End()
	return preprocessor.Token{
		Token: token.Token{Kind: token.KindEOF, Line: endLine, Character: endChar},
		File:  last.File,
	}
}

// advance consumes and returns the current token. It never advances past
// EOF.
func (p *parser) advance() preprocessor.Token {
	tok := p.peek()
	if tok.Kind != token.KindEOF {
		p.pos++
	}
	return tok
}

// expectIdent consumes the current token if it's an identifier, else
// records an error and leaves the cursor where it is (so the caller's
// error-recovery path can decide what to skip).
func (p *parser) expectIdent(clause string) (preprocessor.Token, bool) {
	tok := p.peek()
	if tok.Kind != token.KindIdent {
		p.errorf(tok, nameClause(tok, clause), "expected an identifier, found %q", tok.Text)
		return tok, false
	}
	p.advance()
	return tok, true
}

// nameClause is the clause for a missing name at tok: a reserved word written
// there is the matter of 5.6.2 and Annex B, whatever was being declared.
func nameClause(tok preprocessor.Token, clause string) string {
	if tok.Kind == token.KindKeyword {
		return "5.6.2, B"
	}
	return clause
}

func (p *parser) errorf(tok preprocessor.Token, clause, format string, args ...any) {
	p.errs = append(p.errs, Error{Clause: clause, File: tok.File, Line: tok.Line, Character: tok.Character, Message: fmt.Sprintf(format, args...)})
}

// softErrorf is errorf for an error the parser reads past without losing
// anything, such as "!!a" for "!(!a)": an expression parsed from its own span
// keeps its tree when its only errors are these (see spanFailed).
func (p *parser) softErrorf(tok preprocessor.Token, clause, format string, args ...any) {
	p.errorf(tok, clause, format, args...)
	p.soft++
}

// namePosition returns the ast.Position a declaration's Position field
// should start with, given the token that names it -- spanning the name
// itself, so a declaration with no body to span still has a usable range.
//
// The End half is set here rather than at each call site because leaving
// it to the caller did not work: only the seven declarations that go on to
// span a real body (container, package, class, function, task, constraint)
// ever assigned one, so every OTHER declaration -- variable, port,
// parameter, typedef, enum member, import, instantiation -- carried
// End{0,0} against a nonzero start, i.e. a BACKWARDS range rather than
// merely an empty one. Every half-open containment test a consumer builds
// on Position/End fails for those, and an LSP documentSymbol whose
// range.end precedes its range.start is protocol-invalid. Declarations
// that do span a body simply overwrite what this sets.
func (p *parser) namePosition(nameTok preprocessor.Token) ast.Position {
	endLine, endCharacter := endOfName(nameTok)
	return ast.Position{
		File: nameTok.File, Line: nameTok.Line, Character: nameTok.Character,
		EndLine: endLine, EndCharacter: endCharacter,
		Expansion: p.expansionOf(nameTok),
	}
}

// expansionOf is the macro use tok was expanded from, nil if it was not. The
// Expansion is made once per use, so every node from one use shares it.
func (p *parser) expansionOf(tok preprocessor.Token) *ast.Expansion {
	var chain []*preprocessor.Token
	for t := tok.InvokedFrom; t != nil && len(chain) < maxExpansionChain; t = t.InvokedFrom {
		if _, ok := p.expansions[t]; ok {
			break
		}
		chain = append(chain, t)
	}
	if p.expansions == nil && len(chain) > 0 {
		p.expansions = map[*preprocessor.Token]*ast.Expansion{}
	}
	// Make the outermost first, so each inner use can point at it.
	for i := len(chain) - 1; i >= 0; i-- {
		use := chain[i]
		name := strings.TrimPrefix(use.Text, "`")
		// The use spans the tick and the name, "`NAME".
		el, ec := use.Line, use.Character+1+token.UTF16Len(name)
		var outer *ast.Expansion
		if use.InvokedFrom != nil {
			outer = p.expansions[use.InvokedFrom]
		}
		p.expansions[use] = &ast.Expansion{
			Macro: name,
			Use:   ast.Position{File: use.File, Line: use.Line, Character: use.Character, EndLine: el, EndCharacter: ec, Expansion: outer},
		}
	}
	if tok.InvokedFrom == nil {
		return nil
	}
	return p.expansions[tok.InvokedFrom]
}

// maxExpansionChain bounds the walk out through nested macro uses.
const maxExpansionChain = 10000

// parenGroupEnd returns the index of the ')' that closes the parenthesized
// group the cursor is inside (the cursor is just past its '('), or, if that
// ')' is missing, the index of the first ';' or the end of input.
//
// In a declaration-level list (a parameter value list, a constructor argument
// list) a ';' can never appear inside the parentheses, so meeting one means the
// ')' is missing, and the list must stop there instead of running on through
// the declarations that follow. The scan only bounds; it consumes nothing.
func (p *parser) parenGroupEnd() int {
	depth := 0
	for i := p.pos; i < len(p.toks); i++ {
		switch p.toks[i].Kind {
		case token.KindLParen, token.KindLBrack, token.KindLBrace, token.KindTickLBrace:
			depth++
		case token.KindRBrack, token.KindRBrace:
			if depth > 0 {
				depth--
			}
		case token.KindRParen:
			if depth == 0 {
				return i
			}
			depth--
		case token.KindSemi:
			return i
		}
	}
	return len(p.toks)
}

// parenGroupLimit is the exclusive upper bound of the tokens a parenthesized
// list may use: through its closing ')', or up to but NOT including the ';' or
// end of input that stands in for a missing one, so the terminator is left
// for the enclosing construct to consume.
func (p *parser) parenGroupLimit() int {
	end := p.parenGroupEnd()
	if end < len(p.toks) && p.toks[end].Kind == token.KindRParen {
		return end + 1
	}
	return end
}

// tokensSpan is the span from the start of toks[0] through the end of the last
// token, for a node that covers a run of tokens rather than a single name (a
// positional override or connection, a wildcard). End is clamped so it never
// precedes Start (tokens from a macro expansion can be positioned out of order
// relative to their invocation). toks must not be empty.
func (p *parser) tokensSpan(toks []preprocessor.Token) ast.Position {
	first := toks[0]
	pos := ast.Position{File: first.File, Line: first.Line, Character: first.Character, Expansion: p.expansionOf(first)}
	pos.EndLine, pos.EndCharacter = toks[len(toks)-1].End()
	if pos.EndLine < pos.Line || (pos.EndLine == pos.Line && pos.EndCharacter < pos.Character) {
		pos.EndLine, pos.EndCharacter = pos.Line, pos.Character
	}
	return pos
}

// endOfName returns the End position for a declaration that has no body to
// span: just past the last character of its own name. Applied to every
// declaration by namePosition, and re-applied explicitly by a prototype
// (extern / pure virtual / DPI import function or task, an extern or pure
// constraint), which takes the body-spanning path but has no body.
//
// Deliberately name-WIDTH, not zero-width. A zero-width End makes the
// declaration's span contain nothing at all, including the name's own
// first column, which breaks every half-open "is this position inside that
// declaration" test a consumer builds on Position/End -- sigils' hover and
// goto-definition on a file-scope DPI import would find nothing for
// exactly this reason. It also makes an LSP documentSymbol's selectionRange
// (the name) fall outside its range (the declaration), which the protocol
// forbids. Matching the convention every other name-only declaration here
// follows (a typedef, an enum member, a variable) costs nothing and
// avoids both.
func endOfName(nameTok preprocessor.Token) (endLine, endCharacter int) {
	return nameTok.Line, nameTok.Character + token.UTF16Len(nameTok.Text)
}

// starPending is a clocking event "@*" or "@(*)" read at at (a property or
// sequence operand, LRM A.2.10) that is reported once the kind of what it leads
// is known: a sequence_expr (16.7) or a property_expr (16.12). def is the
// clause to use if nothing decides it, empty for none. lead is set while the
// event begins a parenthesised group, whose parseParen decides it.
type starPending struct {
	at   preprocessor.Token
	def  string
	lead bool
}

// parenContext is what parsePropOperand tells parseParen about its group.
type parenContext struct {
	clause          string
	soft, inherited bool
	minBP           int
}
