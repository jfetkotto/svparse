// Package lexer scans SystemVerilog/Verilog source text into a token
// stream (see the sibling token package for the vocabulary). It is
// error-tolerant by design: unrecognized input never stops scanning or
// panics, it's tagged token.KindInvalid and lexing continues, since a
// language server has to make sense of source that's broken mid-edit far
// more often than a batch tool does.
package lexer

import (
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/jfetkotto/svparse/v2/token"
)

// Error is a non-fatal problem noticed while lexing (an unrecognized
// character, an unterminated comment or string). Lex never stops or
// panics because of one -- Errors accumulates them for a caller to
// surface as diagnostics if it wants to.
type Error struct {
	Line      int
	Character int
	Message   string
	// Clause is the IEEE 1800-2023 clause that states the rule, "" for none.
	Clause string
}

// Lex tokenizes src in full. The returned token slice always ends with
// exactly one token.KindEOF token, so a caller (the parser, chiefly)
// never needs a separate end-of-input check.
//
// Each token's Text is a slice of src, not a copy, so lexing a file costs one
// allocation per token less. The other side of that is retention: any one
// Text that is kept keeps the whole of src alive. A caller that holds a token
// text past the life of the tokens (a name in a long-lived index, say, while
// the file is edited) should strings.Clone it.
func Lex(src string) ([]token.Token, []Error) {
	l := newLexer(src)
	l.run()
	return l.toks, l.errs
}

// LexWithComments is Lex that also returns the comments it skipped, in source
// order. The tokens and errors are exactly what Lex returns for the same
// source: keeping comments never changes the token stream.
//
// A comment's Text, like a token's, is a slice of src: keeping one keeps all
// of src alive, so a caller that holds it long-term should strings.Clone it.
func LexWithComments(src string) ([]token.Token, []token.Comment, []Error) {
	l := newLexer(src)
	l.keepComments = true
	l.run()
	return l.toks, l.comments, l.errs
}

// newLexer makes room for the tokens of src at the outset, from the length of
// a typical one with its space: growing the slice token by token copied it
// several times over.
func newLexer(src string) *lexer {
	return newLexerMapping(src, maxMappedLen)
}

// maxMappedLen is the longest source mapOffsets maps. Its offsets are int32,
// half the memory of int for a map with one entry per rune, so a longer source
// would wrap them negative and text would slice out of range and panic. Such a
// source copies its texts instead.
const maxMappedLen = math.MaxInt32

// newLexerMapping is newLexer with the longest source to map given, so a test
// can cross that limit without a 2 GiB source.
func newLexerMapping(src string, maxMapped int) *lexer {
	l := &lexer{src: src, runes: []rune(src), toks: make([]token.Token, 0, len(src)/bytesPerToken+1)}
	if !isASCII(src) {
		l.mapOffsets(maxMapped)
	}
	return l
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// mapOffsets records where each rune of a source that is not all ASCII starts
// in its bytes, so that text can still slice the source. A source that is not
// valid UTF-8 keeps no map: []rune turned each bad byte into U+FFFD, and text
// copies the runes so that a token's text stays exactly what it was. Nor does
// one longer than maxMapped, whose byte offsets need not fit in an int32.
func (l *lexer) mapOffsets(maxMapped int) {
	if len(l.src) > maxMapped || !utf8.ValidString(l.src) {
		l.copyText = true
		return
	}
	l.offsets = make([]int32, 0, len(l.runes)+1)
	for b := range l.src {
		l.offsets = append(l.offsets, int32(b))
	}
	l.offsets = append(l.offsets, int32(len(l.src)))
}

// text is the source text of runes [a, b). It is a slice of the source, not a
// copy: one string per token was most of what lexing allocated. The tokens
// (and what is built from them) therefore keep the source text alive.
func (l *lexer) text(a, b int) string {
	switch {
	case l.copyText:
		return string(l.runes[a:b])
	case l.offsets != nil:
		return l.src[l.offsets[a]:l.offsets[b]]
	}
	return l.src[a:b]
}

const bytesPerToken = 6

type lexer struct {
	src   string
	runes []rune
	// offsets maps a rune index to its byte offset in src, with one more entry
	// for the end; nil when src is all ASCII and the two are the same.
	offsets []int32
	// copyText is set when src is not valid UTF-8, or too long to map (see
	// mapOffsets).
	copyText bool
	i        int
	line     int
	char     int // UTF-16 column

	toks []token.Token
	errs []Error

	// keepComments makes skipLineComment and skipBlockComment record what they
	// skip into comments; otherwise they only skip.
	keepComments bool
	comments     []token.Comment

	// inDefine is set from a `define directive to the end of its logical
	// line: there a line comment ending in '\' leaves the backslash to
	// continue the macro text (see skipLineComment).
	inDefine bool

	// brokeLine is set when a block comment inside a define spanned lines.
	// The define goes on only if a continuation is the next token, which
	// emit decides, as collectLogicalLine does in the preprocessor.
	brokeLine bool

	// inMacroString is set between a macro body's “ `" “ quotes, where the
	// text is stringized rather than read as code: a lone "'" there is a
	// tick, not a malformed number ("`"callback 'METHOD'`"" in UVM).
	inMacroString bool
	// macroTriple is set when that string was opened by `""".
	macroTriple bool
}

func (l *lexer) run() {
	for l.i < len(l.runes) {
		r := l.runes[l.i]
		switch {
		case isWhitespace(r):
			if r == '\n' {
				l.inDefine, l.brokeLine, l.inMacroString = false, false, false
			}
			l.advance()
		case r == '/' && l.peek(1) == '/':
			l.skipLineComment()
		case r == '/' && l.peek(1) == '*':
			l.skipBlockComment()
		case r == '\\':
			l.scanEscapedIdent()
		case r == '$':
			l.scanDollarOrSystemIdent()
		case r == '\'' || isDecDigit(r):
			l.scanNumber()
		case r == '"':
			l.scanStringLiteral()
		case r == '`':
			l.scanDirective()
		case isIdentStart(r):
			l.scanIdentOrKeyword()
		case isOperatorStart(r):
			l.scanOperator()
		default:
			l.emitInvalid()
		}
	}
	l.emit(token.KindEOF, "", l.line, l.char)
}

// advance consumes and returns the current rune, updating line/char.
// Line numbers are zero-based; char is a UTF-16 column (see
// token.UTF16Width). A bare '\r' is treated as zero-width, insignificant
// whitespace -- it doesn't advance the column and (unlike '\n') doesn't
// advance the line either, matching how sigils's own line-splitting already
// strips '\r' rather than counting it as document content.
func (l *lexer) advance() rune {
	r := l.runes[l.i]
	l.i++
	switch r {
	case '\n':
		l.line++
		l.char = 0
	case '\r':
		// zero-width; see doc comment above.
	default:
		l.char += token.UTF16Width(r)
	}
	return r
}

// peek returns the rune at i+offset without consuming it, or 0 if that's
// out of range (0 is never a valid SV source character, so it's a safe
// non-match sentinel for the two-character lookaheads used throughout).
func (l *lexer) peek(offset int) rune {
	idx := l.i + offset
	if idx < 0 || idx >= len(l.runes) {
		return 0
	}
	return l.runes[idx]
}

func (l *lexer) emit(kind token.Kind, text string, line, char int) {
	if l.brokeLine {
		l.brokeLine = false
		l.inDefine = kind == token.KindLineContinuation
	}
	if len(l.toks) == cap(l.toks) && cap(l.toks) >= 256 {
		// A source denser than bytesPerToken (short names, no comments)
		// outgrows the first guess. Doubling copies the tokens about once
		// in all; append's own growth, a quarter at a time for a slice
		// this size, copied them several times over.
		l.toks = append(make([]token.Token, 0, 2*cap(l.toks)), l.toks...)
	}
	l.toks = append(l.toks, token.Token{Kind: kind, Text: text, Line: line, Character: char})
}

func (l *lexer) errorf(line, char int, clause, format string, args ...any) {
	l.errs = append(l.errs, Error{Clause: clause, Line: line, Character: char, Message: fmt.Sprintf(format, args...)})
}

func (l *lexer) skipLineComment() {
	start, line, char := l.i, l.line, l.char
	for l.i < len(l.runes) && l.runes[l.i] != '\n' {
		if l.inDefine && l.runes[l.i] == '\\' && (l.peek(1) == '\n' || (l.peek(1) == '\r' && l.peek(2) == '\n')) {
			// "a // note \" inside a macro body: the comment is dropped but
			// the backslash still continues the macro onto the next line,
			// as tools treat it (basejump's bsg_sync_sync does this).
			break
		}
		l.advance()
	}
	l.recordComment(start, line, char)
}

// recordComment saves the comment that began at rune index start (line, char)
// and ends at the cursor, if comments are being kept. OwnLine is whether the
// last token ended on an earlier line, i.e. nothing but white space precedes
// the comment on its line.
func (l *lexer) recordComment(start, line, char int) {
	if !l.keepComments {
		return
	}
	own := true
	if n := len(l.toks); n > 0 {
		endLine, _ := l.toks[n-1].End()
		own = endLine < line
	}
	l.comments = append(l.comments, token.Comment{
		Text: l.text(start, l.i), Line: line, Character: char, OwnLine: own,
	})
}

func (l *lexer) skipBlockComment() {
	start, startLine, startChar := l.i, l.line, l.char
	l.advance() // '/'
	l.advance() // '*'
	for l.i < len(l.runes) {
		if l.runes[l.i] == '*' && l.peek(1) == '/' {
			l.advance() // '*'
			l.advance() // '/'
			l.recordComment(start, startLine, startChar)
			if l.inDefine && l.line != startLine {
				l.brokeLine = true
			}
			return
		}
		l.advance()
	}
	l.errorf(startLine, startChar, "5.4", "unterminated block comment")
	l.recordComment(start, startLine, startChar) // runs to the end of the file
}

// scanEscapedIdent scans a backslash-escaped identifier: '\' followed by
// a run of non-whitespace characters, terminated by (and not including)
// the next whitespace or end of input. Text is the exact source slice,
// backslash included -- callers that want just the "name" strip it
// themselves; keeping Text as the literal source form is simpler and
// matches every other token kind's Text convention.
//
// Two special cases handled before the general escaped-identifier path:
// '\' immediately followed by a newline ('\n', or '\r\n') is a line
// continuation (KindLineContinuation), not an (attempted) identifier --
// SV “ `define “ bodies use this to continue their replacement text
// onto the next line, and there'd be no other way to represent it, since
// the lexer emits no newline tokens at all. '\' followed by any other
// whitespace or EOF, with zero characters consumed, isn't a valid
// escaped identifier either (the LRM requires at least one character
// after the backslash) -- that's KindInvalid, not a bogus empty-content
// KindIdent.
func (l *lexer) scanEscapedIdent() {
	startLine, startChar := l.line, l.char
	start := l.i
	l.advance() // '\'

	if l.i < len(l.runes) && l.runes[l.i] == '\r' && l.peek(1) == '\n' {
		l.advance() // '\r'
		l.advance() // '\n'
		l.emit(token.KindLineContinuation, l.text(start, l.i), startLine, startChar)
		return
	}
	if l.i < len(l.runes) && l.runes[l.i] == '\n' {
		l.advance()
		l.emit(token.KindLineContinuation, l.text(start, l.i), startLine, startChar)
		return
	}

	if l.inMacroString && l.i < len(l.runes) && l.runes[l.i] == '"' {
		// In a stringized macro text, `"a \"b\" c`", a backslash and a quote
		// are an escaped quote of the string (LRM 22.5.1), not the start of an
		// identifier that would run into the closing `".
		l.advance()
		l.emit(token.KindIdent, `\"`, startLine, startChar)
		return
	}
	for l.i < len(l.runes) && !isWhitespace(l.runes[l.i]) {
		if l.inMacroString && l.runes[l.i] == '`' && l.peek(1) == '"' {
			break // the closing quote of the stringized text is not part of the name
		}
		l.advance()
	}
	if l.i == start+1 {
		l.errorf(startLine, startChar, "5.6.1", "'\\' not followed by an identifier character")
		l.emit(token.KindInvalid, l.text(start, l.i), startLine, startChar)
		return
	}
	l.emit(token.KindIdent, l.text(start, l.i), startLine, startChar)
}

// scanDollarOrSystemIdent scans a system task/function name ($display,
// $clog2, ...): '$' immediately followed by an identifier. A '$' not
// followed by an identifier start is its own token.KindDollar token (used
// standalone, e.g. an unbounded queue/range like "q[$]").
func (l *lexer) scanDollarOrSystemIdent() {
	startLine, startChar := l.line, l.char
	start := l.i
	l.advance() // '$'
	if l.i < len(l.runes) && isIdentStart(l.runes[l.i]) {
		for l.i < len(l.runes) && isIdentChar(l.runes[l.i]) {
			l.advance()
		}
		l.emit(token.KindSystemIdent, l.text(start, l.i), startLine, startChar)
		return
	}
	l.emit(token.KindDollar, "$", startLine, startChar)
}

func (l *lexer) scanIdentOrKeyword() {
	startLine, startChar := l.line, l.char
	start := l.i
	for l.i < len(l.runes) && isIdentChar(l.runes[l.i]) {
		l.advance()
	}
	text := l.text(start, l.i)
	kind := token.KindIdent
	if token.Keywords[text] {
		kind = token.KindKeyword
	}
	l.emit(kind, text, startLine, startChar)
}

func (l *lexer) emitInvalid() {
	startLine, startChar := l.line, l.char
	r := l.advance()
	l.emit(token.KindInvalid, string(r), startLine, startChar)
	l.errorf(startLine, startChar, "5.2", "unrecognized character %q", r)
}

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
}

// isIdentStart/isIdentChar are the SV grammar's ASCII-only identifier
// production (Annex A: [a-zA-Z_][a-zA-Z0-9_$]*), kept in the token package
// so every consumer that has to agree on where an identifier begins and
// ends -- this lexer, and anything downstream deciding what word a cursor
// sits on or whether a proposed name is writable -- shares one definition
// rather than approximating it separately. See token/ident.go.
func isIdentStart(r rune) bool { return token.IsIdentStart(r) }

func isIdentChar(r rune) bool { return token.IsIdentChar(r) }
