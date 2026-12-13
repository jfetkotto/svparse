package lexer

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/token"
)

// scanNumber handles every SV numeric literal form: plain/real decimal
// numbers, based numbers ([size]'[s]base value), the unbased-unsized
// literal, and time literals (a number immediately followed, with no
// intervening whitespace, by a time unit). It's invoked whenever the
// current character is a decimal digit (the start of a size prefix or a
// plain/real number) or a bare "'" (an unsized based number, an
// unbased-unsized literal, or '{ ).
func (l *lexer) scanNumber() {
	startLine, startChar := l.line, l.char
	start := l.i

	if l.runes[l.i] == '\'' {
		l.scanTickPrefixedLiteral(startLine, startChar, start, "")
		return
	}

	l.consumeDecimalDigits()
	sizeText := string(l.runes[start:l.i])

	// After '#' or '##' the number is a delay, an unsigned number (LRM A.2.2.3
	// delay_value), never the size of a literal: "#1 'h10" and "#100'b0" are
	// a delay and then a literal.
	afterDelay := len(l.toks) > 0 && (l.toks[len(l.toks)-1].Kind == token.KindHash || l.toks[len(l.toks)-1].Kind == token.KindHashHash)
	if !afterDelay && l.i < len(l.runes) && l.runes[l.i] == '\'' {
		l.scanTickPrefixedLiteral(startLine, startChar, start, sizeText)
		return
	}
	if j := l.afterWhitespace(l.i); !afterDelay && j > l.i && l.isBasePrefixAt(j) {
		// "32 'd 1": LRM 5.7.1 allows white space between the size and the
		// base. The whole spelling, spaces included, is one token.
		l.advanceTo(j)
		l.scanTickPrefixedLiteral(startLine, startChar, start, sizeText)
		return
	}

	isReal := l.consumeOptionalFraction()
	if l.consumeOptionalExponent() {
		isReal = true
	}

	// A time literal's mantissa can be either plain or real (10ns, 1.5ns);
	// the unit must be immediately adjacent, no whitespace, which
	// matchTimeUnit itself enforces via its trailing-boundary check.
	if _, ok := l.matchTimeUnit(); ok {
		l.emit(token.KindTimeLiteral, string(l.runes[start:l.i]), startLine, startChar)
		return
	}

	text := string(l.runes[start:l.i])
	if isReal {
		l.emit(token.KindRealLiteral, text, startLine, startChar)
	} else {
		l.emit(token.KindIntLiteral, text, startLine, startChar)
	}
}

// scanTickPrefixedLiteral handles everything starting at a "'": the
// assignment-pattern open delimiter '{, the unbased-unsized literal ('0
// '1 'x 'X 'z 'Z -- only legal without a size prefix), and based numbers
// ([s]base value). sizeText is the size digit run the caller already
// scanned ("" if this literal has no size prefix, i.e. it started at the
// "'" itself); start/startLine/startChar mark the beginning of the whole
// token, size included.
func (l *lexer) scanTickPrefixedLiteral(startLine, startChar, start int, sizeText string) {
	l.advance() // '

	if l.i < len(l.runes) && l.runes[l.i] == '{' {
		l.advance()
		l.emit(token.KindTickLBrace, "'{", startLine, startChar)
		return
	}

	if sizeText == "" && l.i < len(l.runes) && isUnbasedUnsizedDigit(l.runes[l.i]) {
		l.advance()
		l.emit(token.KindUnbasedUnsizedLiteral, string(l.runes[start:l.i]), startLine, startChar)
		return
	}

	if l.inMacroString && !l.baseAhead() {
		// Stringized text is not code (LRM 22.5.1): "it's" and "4's" hold an
		// apostrophe, and the letter after it is read on its own.
		if sizeText != "" {
			l.emit(token.KindIntLiteral, sizeText, startLine, startChar)
		}
		l.emit(token.KindTick, "'", startLine, startChar+token.UTF16Len(sizeText))
		return
	}

	if l.i < len(l.runes) && (l.runes[l.i] == 's' || l.runes[l.i] == 'S') {
		l.advance()
	}
	if l.i >= len(l.runes) || !isBaseLetter(l.runes[l.i]) {
		text := string(l.runes[start:l.i])
		if j := l.afterWhitespace(l.i); j < len(l.runes) && l.runes[j] == '(' && text == sizeText+"'" {
			// The cast operator, "type'(expr)" or the size cast "8'(expr)"
			// (LRM 6.24.1) -- a "'" followed by "(", not a based number at
			// all. White space may come between, as between any two tokens:
			// "(w) ' (x)". The tick is emitted as its own token
			// (KindTick), preceded by the size digits as a plain integer
			// literal when there were any; the "(" that follows is picked
			// up normally by the next call into the dispatch loop.
			if sizeText != "" {
				l.emit(token.KindIntLiteral, sizeText, startLine, startChar)
			}
			l.emit(token.KindTick, "'", startLine, startChar+token.UTF16Len(sizeText))
			return
		}
		if text == "'" && l.inDefine && l.i < len(l.runes) && (isIdentStart(l.runes[l.i]) || l.runes[l.i] == '`' && l.peek(1) == '`') {
			// In a macro body, "'NAME" is a tick before a formal argument
			// ("'_VERIFIED_" or "'``_VERIFIED_", with the actual "{1, 2}"
			// reading "'{1, 2}"):
			// substitute joins the two once the actual is known.
			l.emit(token.KindTick, text, startLine, startChar)
			return
		}
		l.errorf(startLine, startChar, "5.7.1", "malformed numeric literal %q", text)
		l.emit(token.KindInvalid, text, startLine, startChar)
		return
	}
	base := l.runes[l.i]
	l.advance()
	if j := l.afterBlanks(l.i); j > l.i && l.spacedDigitsAt(j, base) {
		// "'b 0": white space is also allowed between the base and the digits.
		l.advanceTo(j)
	}
	digits := l.i
	l.consumeBaseDigits(base)
	if l.i == digits && !l.backtickAfterBlanks(l.i) {
		// "8'd-6": the digits are missing (a macro may supply them, hence the
		// backtick exception). A sign belongs before the size (LRM 5.7.1).
		l.errorf(startLine, startChar, "5.7.1", "based literal %q has no digits", string(l.runes[start:l.i]))
	}
	l.checkBasedDigits(startLine, startChar, sizeText, base, digits)
	l.emit(token.KindIntLiteral, string(l.runes[start:l.i]), startLine, startChar)
}

// baseAhead reports whether the cursor, just past a "'", is at the base of a
// based literal, with or without its signing "s" (LRM 5.7.1).
func (l *lexer) baseAhead() bool {
	i := l.i
	if i < len(l.runes) && (l.runes[i] == 's' || l.runes[i] == 'S') {
		i++
	}
	return i < len(l.runes) && isBaseLetter(l.runes[i])
}

// checkBasedDigits reports what LRM 5.7.1 forbids in a based literal whose
// digits run from index digits to the cursor: a size of zero, an underscore
// as the first character of the digits, and in a decimal literal an x, z or ?
// digit next to other digits (one alone stands for every bit).
func (l *lexer) checkBasedDigits(line, char int, sizeText string, base rune, digits int) {
	text := string(l.runes[digits:l.i])
	if text == "" || strings.ContainsRune(text, '`') {
		return
	}
	if sizeText != "" && strings.Trim(sizeText, "0_") == "" {
		l.errorf(line, char, "5.7.1", "the size of a literal must not be zero")
	}
	if text[0] == '_' {
		l.errorf(line, char, "5.7.1", "an underscore cannot be the first character of a number")
	}
	if base == 'd' || base == 'D' {
		if rest := strings.ReplaceAll(text, "_", ""); len(rest) > 1 && strings.ContainsAny(rest, "xXzZ?") {
			l.errorf(line, char, "5.7.1", "a decimal literal's digits cannot include x, z or ? with other digits")
		}
	}
}

// afterWhitespace returns the index of the first non-whitespace rune at or
// after from (len(l.runes) if there is none).
func (l *lexer) afterWhitespace(from int) int {
	for from < len(l.runes) && isWhitespace(l.runes[from]) {
		from++
	}
	return from
}

// afterBlanks is afterWhitespace limited to spaces and tabs: it stops at a
// line break. See spacedDigitsAt for why the digits must be on the base's line.
func (l *lexer) afterBlanks(from int) int {
	for from < len(l.runes) && (l.runes[from] == ' ' || l.runes[from] == '\t') {
		from++
	}
	return from
}

// advanceTo advances the lexer to index j, keeping line/column tracking.
func (l *lexer) advanceTo(j int) {
	for l.i < j {
		l.advance()
	}
}

// isBasePrefixAt reports whether a based-literal prefix, a tick, an optional
// s/S, and a base letter, starts at index j. A tick followed by anything else
// ("8 '(x)", "3 'x") is not one, so the size stays a plain integer.
func (l *lexer) isBasePrefixAt(j int) bool {
	if j >= len(l.runes) || l.runes[j] != '\'' {
		return false
	}
	j++
	if j < len(l.runes) && (l.runes[j] == 's' || l.runes[j] == 'S') {
		j++
	}
	return j < len(l.runes) && isBaseLetter(l.runes[j])
}

// spacedDigitsAt reports whether the digits of a based literal start at j,
// after blanks that followed the base letter.
//
// This deliberately departs from LRM 5.7.1, which also allows a line break
// between the base and the digits. Source is routinely read mid-edit, and a
// bare "'h" at the end of a line followed by a line that starts with valid
// hex digits ("a = b;", "f(x);", "endmodule") would otherwise have the next
// line's first token swallowed into the literal; a word made only of digit
// characters ("a", "bad") cannot be told apart from a value. Requiring the
// digits on the base's own line costs nothing in practice, since splitting a
// literal across lines is vanishingly rare, and keeps an unfinished line from
// damaging the next one.
//
// The run of digits must also not be the beginning of a longer identifier
// ("'h add_item" is not a value).
func (l *lexer) spacedDigitsAt(j int, base rune) bool {
	valid := baseDigit(base)
	if j >= len(l.runes) || l.runes[j] == '_' || !valid(l.runes[j]) {
		return false
	}
	for j < len(l.runes) && (l.runes[j] == '_' || valid(l.runes[j])) {
		j++
	}
	return j >= len(l.runes) || !token.IsIdentChar(l.runes[j])
}

func (l *lexer) consumeOptionalFraction() bool {
	if l.i < len(l.runes) && l.runes[l.i] == '.' && l.i+1 < len(l.runes) && isDecDigit(l.runes[l.i+1]) {
		l.advance() // '.'
		l.consumeDecimalDigits()
		return true
	}
	return false
}

func (l *lexer) consumeOptionalExponent() bool {
	if l.i >= len(l.runes) || (l.runes[l.i] != 'e' && l.runes[l.i] != 'E') {
		return false
	}
	save, saveLine, saveChar := l.i, l.line, l.char
	l.advance() // e/E
	if l.i < len(l.runes) && (l.runes[l.i] == '+' || l.runes[l.i] == '-') {
		l.advance()
	}
	if l.i < len(l.runes) && isDecDigit(l.runes[l.i]) {
		l.consumeDecimalDigits()
		return true
	}
	// Not actually an exponent (e.g. a bare "3e" or "3e+" with no digits
	// after) -- back out so "e"/"e+" is left for the next token, not
	// silently swallowed into a malformed number.
	l.i, l.line, l.char = save, saveLine, saveChar
	return false
}

// matchTimeUnit checks for one of the six SV time units immediately at
// the cursor (no whitespace before it, since the caller only calls this
// right after scanning a number) and, if found, consumes it -- but only
// if the character right after the unit isn't itself an identifier
// character, so "10nsx" doesn't get misread as the time literal "10ns"
// followed by a stray "x"; it's left as the plain number "10" followed by
// the identifier "nsx" instead.
func (l *lexer) matchTimeUnit() (string, bool) {
	for _, unit := range []string{"ms", "us", "ns", "ps", "fs", "s"} {
		n := len(unit)
		matched := true
		for k := range n {
			if l.peek(k) != rune(unit[k]) {
				matched = false
				break
			}
		}
		if !matched || isIdentChar(l.peek(n)) {
			continue
		}
		for range n {
			l.advance()
		}
		return unit, true
	}
	return "", false
}

func (l *lexer) consumeDecimalDigits() {
	for l.i < len(l.runes) && (isDecDigit(l.runes[l.i]) || l.runes[l.i] == '_') {
		l.advance()
	}
}

// consumeBaseDigits consumes value digits (plus '_' separators) valid for
// base (one of b/B o/O d/D h/H). It doesn't enforce every LRM well-
// formedness rule -- e.g. a decimal-base value is technically only
// allowed to be a plain digit run OR a single x/z digit, never a mix --
// that's a semantic well-formedness check, not a lexical one, and out of
// scope for this package (see the "purely syntactic" design principle).
func (l *lexer) consumeBaseDigits(base rune) {
	valid := baseDigit(base)
	for l.i < len(l.runes) && (l.runes[l.i] == '_' || valid(l.runes[l.i])) {
		l.advance()
	}
}

func baseDigit(base rune) func(rune) bool {
	switch base {
	case 'b', 'B':
		return func(r rune) bool { return r == '0' || r == '1' || isXZQ(r) }
	case 'o', 'O':
		return func(r rune) bool { return (r >= '0' && r <= '7') || isXZQ(r) }
	case 'h', 'H':
		return func(r rune) bool {
			return isDecDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') || isXZQ(r)
		}
	default: // 'd', 'D'
		return func(r rune) bool { return isDecDigit(r) || isXZQ(r) }
	}
}

func isXZQ(r rune) bool {
	switch r {
	case 'x', 'X', 'z', 'Z', '?':
		return true
	}
	return false
}

func isDecDigit(r rune) bool { return r >= '0' && r <= '9' }

func isUnbasedUnsizedDigit(r rune) bool {
	switch r {
	case '0', '1', 'x', 'X', 'z', 'Z':
		return true
	}
	return false
}

func isBaseLetter(r rune) bool {
	switch r {
	case 'b', 'B', 'o', 'O', 'd', 'D', 'h', 'H':
		return true
	}
	return false
}

// backtickAfterBlanks reports whether a macro use follows at i, after any
// blanks, or in a define body a name that may be a formal argument: the
// digits of a based literal may come from either ("8'h k8", LRM 22.5.1).
func (l *lexer) backtickAfterBlanks(i int) bool {
	j := l.afterBlanks(i)
	if j >= len(l.runes) {
		return false
	}
	return l.runes[j] == '`' || l.inDefine && isIdentStart(l.runes[j])
}
