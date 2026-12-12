package lexer

import "github.com/jfetkotto/svparse/v2/token"

// scanDirective scans whatever follows a backtick: a compiler directive
// (a backtick immediately followed by an identifier -- “ `define“,
// “ `ifdef“, “ `include“, “ `timescale“, ...; Text excludes the
// backtick), the macro token-paste operator (two adjacent backticks,
// KindPaste), a macro stringize delimiter (“ `" “, KindMacroQuote), or an
// escaped quote inside one (“ `\`" “, KindMacroEscQuote, LRM 22.5.1).
// None of these is
// interpreted here -- a preprocessor consumes them from the token stream
// this lexer produces (expanding a directive/macro reference, or
// resolving a paste/stringize pair during expansion -- see
// preprocessor.substitute).
func (l *lexer) scanDirective() {
	startLine, startChar := l.line, l.char
	l.advance() // '`'

	if l.i < len(l.runes) && l.runes[l.i] == '`' {
		l.advance()
		l.emit(token.KindPaste, "``", startLine, startChar)
		return
	}
	if l.i+2 < len(l.runes) && l.runes[l.i] == '\\' && l.runes[l.i+1] == '`' && l.runes[l.i+2] == '"' {
		l.advance()
		l.advance()
		l.advance()
		l.emit(token.KindMacroEscQuote, "`\\`\"", startLine, startChar)
		return
	}
	if l.i < len(l.runes) && l.runes[l.i] == '"' {
		quote := "`\""
		// IEEE 1800-2023 22.5.1. Inside a string opened by a single quote the
		// next one closes it, and two more are a string of their own.
		if l.atTripleQuote() && (!l.inMacroString || l.macroTriple) {
			quote = "`\"\"\""
			l.advance()
			l.advance()
		}
		l.advance()
		l.inMacroString = !l.inMacroString
		l.macroTriple = l.inMacroString && len(quote) > 2
		l.emit(token.KindMacroQuote, quote, startLine, startChar)
		return
	}

	if l.i >= len(l.runes) || !isIdentStart(l.runes[l.i]) {
		l.errorf(startLine, startChar, "22.5.1", "'`' not followed by a directive name")
		l.emit(token.KindInvalid, "`", startLine, startChar)
		return
	}

	start := l.i
	for l.i < len(l.runes) && isIdentChar(l.runes[l.i]) {
		l.advance()
	}
	name := string(l.runes[start:l.i])
	l.emit(token.KindDirective, name, startLine, startChar)
	if name == "define" {
		l.inDefine = true // after emit, which may end an earlier define
	}
}
