package lexer

import (
	"sort"

	"github.com/jfetkotto/svparse/v2/token"
)

// multiCharOperators lists every operator/punctuation lexeme longer than
// one character. Sorted by descending length at init time (rather than
// relying on manual ordering below staying correct forever) so maximal
// munch is always right regardless of the order entries are added in:
// "<<<=" must be tried before "<<<" before "<<=" before "<<" before "<".
//
// '{ is deliberately absent -- it's fully handled by scanNumber's
// tick-prefixed-literal path (see number.go), which owns every "'"-led
// token, so it never reaches this table.
var multiCharOperators = []struct {
	text string
	kind token.Kind
}{
	{"<<<=", token.KindAShlAssign}, {">>>=", token.KindAShrAssign},

	{"===", token.KindCaseEq}, {"!==", token.KindCaseNe},
	{"==?", token.KindWildEq}, {"!=?", token.KindWildNe},
	{"<<=", token.KindShlAssign}, {">>=", token.KindShrAssign},
	{"<<<", token.KindAShl}, {">>>", token.KindAShr},
	{"->>", token.KindNonblockTrigger},
	{"|->", token.KindImplies}, {"|=>", token.KindImpliesNext},
	{"<->", token.KindEquiv},
	{"+/-", token.KindPlusSlashMinus}, {"+%-", token.KindPlusPercentMinus},

	{"==", token.KindEq}, {"!=", token.KindNe}, {"<=", token.KindLe}, {">=", token.KindGe},
	{"&&", token.KindAndAnd}, {"||", token.KindOrOr}, {"**", token.KindStarStar},
	{"<<", token.KindShl}, {">>", token.KindShr},
	{"++", token.KindInc}, {"--", token.KindDec},
	{"+=", token.KindAddAssign}, {"-=", token.KindSubAssign}, {"*=", token.KindMulAssign},
	{"/=", token.KindQuoAssign}, {"%=", token.KindRemAssign},
	{"&=", token.KindAndAssign}, {"|=", token.KindOrAssign}, {"^=", token.KindXorAssign},
	{"::", token.KindColonColon}, {"##", token.KindHashHash},
	{".*", token.KindDotStar}, {"->", token.KindArrow},
	{"+:", token.KindPlusColon}, {"-:", token.KindMinusColon},
	{":=", token.KindColonAssign}, {":/", token.KindColonSlash},
	{"(*", token.KindAttrOpen}, {"*)", token.KindAttrClose},
	{"~&", token.KindNand}, {"~|", token.KindNor}, {"~^", token.KindXnor}, {"^~", token.KindXnorAlt},
}

// multiCharByFirstRune buckets multiCharOperators by their first rune, so
// scanOperator tries only the handful of candidates that could possibly
// match instead of all of them.
//
// The most frequent punctuation in SystemVerilog -- ';' ',' '(' ')' '.' --
// starts no multi-character operator at all; without the buckets each would
// fail every entry in the table before reaching the single-character map. That is the
// hottest loop in the lexer, and the lexer runs over every file on every
// rescan.
var multiCharByFirstRune map[rune][]struct {
	text string
	kind token.Kind
}

func init() {
	sort.Slice(multiCharOperators, func(i, j int) bool {
		return len(multiCharOperators[i].text) > len(multiCharOperators[j].text)
	})
	multiCharByFirstRune = make(map[rune][]struct {
		text string
		kind token.Kind
	})
	// Built from the already length-sorted slice, so each bucket inherits
	// the longest-first order maximal munch depends on.
	for _, op := range multiCharOperators {
		r := rune(op.text[0])
		multiCharByFirstRune[r] = append(multiCharByFirstRune[r], op)
	}
}

var singleCharOperators = map[rune]token.Kind{
	'+': token.KindAdd, '-': token.KindSub, '*': token.KindMul, '/': token.KindQuo, '%': token.KindRem,
	'&': token.KindAmp, '|': token.KindPipe, '^': token.KindCaret, '~': token.KindTilde, '!': token.KindBang,
	'<': token.KindLt, '>': token.KindGt, '=': token.KindAssign, '?': token.KindQuest, ':': token.KindColon,
	';': token.KindSemi, ',': token.KindComma, '.': token.KindDot, '#': token.KindHash, '@': token.KindAt,
	'(': token.KindLParen, ')': token.KindRParen, '{': token.KindLBrace, '}': token.KindRBrace,
	'[': token.KindLBrack, ']': token.KindRBrack,
	// ' and $ are NOT here: scanNumber and scanDollarOrSystemIdent own
	// them respectively, both dispatched earlier since they need
	// lookahead beyond what a fixed-width table entry can express.
}

func isOperatorStart(r rune) bool {
	_, ok := singleCharOperators[r]
	return ok
}

// scanOperator matches the longest operator/punctuation lexeme starting
// at the cursor, trying every multi-character candidate before falling
// back to the single-character table.
func (l *lexer) scanOperator() {
	startLine, startChar := l.line, l.char

	// "(*)" is the all-signals event control "@(*)" (LRM 9.4.2.2), not the
	// start of an attribute: an attribute needs content, and reading it as
	// "(*" ")" would make every "always @(*)" malformed. Emitted as three tokens.
	if l.matchesAt("(*)") {
		l.advance()
		l.emit(token.KindLParen, "(", startLine, startChar)
		l.advance()
		l.emit(token.KindMul, "*", startLine, startChar+1)
		l.advance()
		l.emit(token.KindRParen, ")", startLine, startChar+2)
		return
	}

	for _, op := range multiCharByFirstRune[l.runes[l.i]] {
		if l.matchesAt(op.text) && !l.slashStartsComment(l.i+len(op.text)-1) {
			l.advanceN(len(op.text))
			l.emit(op.kind, op.text, startLine, startChar)
			return
		}
	}

	r := l.runes[l.i]
	if kind, ok := singleCharOperators[r]; ok {
		l.advance()
		l.emit(kind, l.text(l.i-1, l.i), startLine, startChar)
		return
	}

	// Unreachable in practice: scanOperator is only invoked (see
	// lexer.go's dispatch) for runes that are keys of singleCharOperators,
	// so the fallback above always matches. Kept as a safety net rather
	// than assumed, consistent with never panicking on unexpected input.
	l.emitInvalid()
}

func (l *lexer) matchesAt(s string) bool {
	for k, want := range s {
		if l.peek(k) != want {
			return false
		}
	}
	return true
}

func (l *lexer) advanceN(n int) {
	for range n {
		l.advance()
	}
}

// slashStartsComment reports whether the rune at i is a '/' that begins a
// comment ("//" or "/*"), which no operator may take: "a ? b ://c" is a colon
// and a comment, not the ":/" of a dist weight.
func (l *lexer) slashStartsComment(i int) bool {
	return i >= 0 && i+1 < len(l.runes) && l.runes[i] == '/' && (l.runes[i+1] == '/' || l.runes[i+1] == '*')
}
