package preprocessor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/token"
)

// layout is where a token of a macro expansion stands in the expanded text
// (LRM 22.5.1). Its position does not say: that is where it was written, in
// the macro text or in an actual argument, so the tokens of one line of the
// expansion may come from several lines, or files.
type layout uint8

const (
	// laid is set on every token of an expansion. A token without it is laid
	// out as its position says.
	laid layout = 1 << iota
	// spaced is white space, a new line included, before the token: an
	// argument's first token takes the gap before the formal it replaces.
	// A stringized text keeps exactly those gaps.
	spaced
	// newline is a new line before the token in the macro text, one written
	// there with a backslash (LRM 22.5.1). It ends a directive.
	newline
	// actualLine is a new line inside an actual argument. It ends a directive
	// written in the same actual, but is part of the macro text of a
	// nested define the actual is substituted into.
	actualLine
	// openName is set on the start of an escaped identifier split at a paste
	// (see splitEscaped), and inName on each token after it that is part of the
	// name: all that is written without white space (LRM 5.6.1).
	openName
	inName
	// pasted is a paste between the token and the one before it, which
	// mergeTokenPaste left to joinLast because one of them is a macro use.
	pasted
)

// abuts reports whether b starts exactly where a's text ends, by their
// positions in the source.
func abuts(a, b *Token) bool {
	line, char := endOf(a)
	return a.File == b.File && b.Line == line && b.Character == char
}

// endOf is a.End, past the backtick of a macro use, which its Text leaves out.
func endOf(a *Token) (line, char int) {
	line, char = a.End()
	if a.Kind == token.KindDirective {
		char++
	}
	return line, char
}

// gapBefore reports whether toks[i] has white space, or a comment, between it
// and toks[i-1]. The first token has none.
func gapBefore(toks []Token, i int) bool {
	switch {
	case i == 0:
		return false
	case toks[i].layout&laid != 0:
		return toks[i].layout&spaced != 0
	}
	return !abuts(&toks[i-1], &toks[i])
}

// gapAt is gapBefore for a token of a source being read: a file's first token
// joins nothing before the file.
func gapAt(src *tokenSource, i int) bool {
	if i > 0 {
		return gapBefore(src.toks, i)
	}
	l := src.toks[0].layout
	return l&laid == 0 || l&spaced != 0
}

// nextLine reports whether tok is past the end of the line directive is on,
// with line the one its arguments have reached so far.
func nextLine(directive, tok Token, line int) bool {
	if tok.layout&laid == 0 {
		return tok.Line != line
	}
	return tok.layout&newline != 0 || tok.layout&actualLine != 0 && tok.InvokedFrom == directive.InvokedFrom
}

// bodyLayout is the layout in the expansion of the macro text's token body[i],
// or of the actual argument that replaces it.
func bodyLayout(body []Token, i int) layout {
	if i == 0 {
		return laid
	}
	t := &body[i]
	if t.layout&laid != 0 {
		// A new line of an actual is no line of the text it became part of.
		return t.layout &^ actualLine
	}
	if t.Kind != token.KindPaste {
		// White space before a paste is before what follows the paste:
		// "x_ ``n".
		for i > 1 && body[i-1].Kind == token.KindPaste && abuts(&body[i-1], t) {
			i--
			t = &body[i]
		}
	}
	prev := &body[i-1]
	line, char := endOf(prev)
	switch {
	case prev.File != t.File:
		return laid | spaced
	case t.Line > line:
		return laid | spaced | newline
	case t.Line != line || t.Character != char:
		return laid | spaced
	}
	return laid
}

// layActual lays out an actual argument, or a default, in place, as it was
// written. Its first token takes the layout of each formal it replaces instead
// (appendActual): the argument's own leading and trailing white space is
// dropped. The tokens must be the caller's own, not a source's.
func layActual(toks []Token) {
	open := false // in a split name that starts in this argument, not around it
	for k := range toks {
		t := &toks[k]
		l := laid | t.layout&openName
		open = t.layout&openName != 0 || open && t.layout&(inName|spaced) == inName
		if open {
			l |= t.layout & inName
		}
		switch {
		case k == 0:
		case t.layout&laid != 0:
			l |= t.layout & (spaced | pasted)
			if t.layout&(newline|actualLine) != 0 {
				l |= actualLine
			}
		default:
			prev := &toks[k-1]
			line, char := endOf(prev)
			if prev.File != t.File || t.Line != line || t.Character != char {
				l |= spaced
			}
			if t.Line != line {
				l |= actualLine
			}
		}
		t.layout = l
	}
}

// appendActual appends the tokens of a laid out actual argument, the first
// with the layout of the formal they replace. In a split escaped name they are
// part of the name, up to white space.
func appendActual(expansion, actual []Token, formal layout) []Token {
	n := len(expansion)
	expansion = append(expansion, actual...)
	expansion[n].layout = formal | expansion[n].layout&openName
	if formal&inName != 0 {
		for k := n + 1; k < len(expansion) && expansion[k].layout&spaced == 0; k++ {
			expansion[k].layout |= inName
		}
	}
	return expansion
}

// textPerStep is how much text (in bytes) costs one step of the budget where
// it is read or copied again (see charge).
const textPerStep = 64

// textPerLex is the same for text that is lexed again too, which takes longer.
const textPerLex = 8

// longestKeyword is more than the length of any keyword (LRM Annex B), so an
// identifier this long stays one however it goes on.
const longestKeyword = 32

// isUse reports whether a backtick and name, beside a paste, is a macro use,
// rather than the start of a macro name the paste completes.
func (p *preprocessor) isUse(name string) bool {
	if name == "__LINE__" || name == "__FILE__" {
		return true
	}
	return p.defined(name)
}

// startUse notes that the macro use src.toks[at] is about to be replaced by its
// text, and reports whether white space is before it.
func (p *preprocessor) startUse(src *tokenSource, at int) bool {
	gap := gapAt(src, at)
	if gap || !p.seam {
		p.plainUse = nil
	}
	if gap {
		p.abut = false
	} else {
		if !p.seam {
			p.abut = at > 0 && p.isLast(src.toks[at-1])
		}
		if !src.charged {
			use := src.toks[at]
			p.plainUse = &use
		}
	}
	p.seam = true
	return gap
}

// endUse notes that all of an expansion was read.
func (p *preprocessor) endUse(src *tokenSource) {
	if src.gapAfter {
		p.seam, p.abut = true, false
		return
	}
	if n := len(src.toks); !p.seam && n > 0 {
		p.plainUse = nil
		p.seam, p.abut = true, p.isLast(src.toks[n-1])
	}
}

// isLast reports whether tok, as read from its source, is the token put last.
// If not, a directive or a dropped token came between.
func (p *preprocessor) isLast(tok Token) bool {
	last, ok := p.last()
	return ok && tok.Kind != token.KindDirective && last.File == tok.File && last.Line == tok.Line &&
		last.Character == tok.Character && last.InvokedFrom == tok.InvokedFrom
}

// joinLast makes tok, read from src just after a macro use or its expansion,
// part of the token put last, if no white space is between them and their texts
// are one token: a use is replaced by its text (LRM 22.5.1), so with P defined
// as foo, `P pasted to _x is foo_x, and so is `P in a_`P part of a_foo.
//
// The token keeps the place its first part was written at. If the first part is
// not from a macro, it takes the origin of the second, as its text is no longer
// what stands there.
//
// Across a paste any two tokens join whose texts are one token, as "<" and "="
// are. Without one only a name, or a number and a name or number, does. An
// escaped name ends at white space (LRM 5.6.1), which its token does not show,
// so joins nothing but the parts of one split at a paste (joinName); a macro use
// left in the output is not expanded text.
//
// "The text specified for macro text shall not be split across" comments,
// numbers, string literals, identifiers, keywords and operators (LRM 22.5.1).
// Where the edge between the two is in the source itself, not within macro text
// or an actual argument, a split identifier or number is joined and reported,
// once for all of its parts; a time literal is a number with its unit (LRM 5.8).
// Two are not such a token: a keyword stays one, as "else" does before a use that
// starts with a name; and a number's base may be followed by its digits from a
// macro (LRM 5.7.1). An operator split at a use is neither joined nor reported:
// "a-`NEG" with -1 for NEG means a - -1. String literals and comments are read
// whole by the lexer, before any use is expanded.
func (p *preprocessor) joinLast(tok Token, src *tokenSource, gap bool) bool {
	if partOfName(tok, src) && p.joinName(tok, gap) {
		return true
	}
	paste := tok.layout&pasted != 0
	if !p.abut || gap || !paste && !identifierTail(tok.Text) && tok.Text != "?" { // a digit too (LRM 5.7.1)
		return false
	}
	last, ok := p.last()
	if !ok || last.Text == "" || last.Text[0] == '\\' {
		return false
	}
	switch last.Kind {
	case token.KindIdent, token.KindKeyword, token.KindIntLiteral, token.KindRealLiteral:
	case token.KindDirective:
		return false
	default:
		if !paste {
			return false
		}
	}
	edge := p.splitEdge(&tok, src)
	if edge != nil && endsInBase(last.Text) {
		edge = nil
	}
	if edge != nil && (last.Kind == token.KindKeyword || p.reserved(tok)) {
		return false
	}
	if last.Kind == token.KindIdent && len(last.Text) >= longestKeyword && identifierTail(tok.Text) {
		if !p.charge(len(tok.Text)/textPerStep, tok) {
			p.stack = nil
			return true
		}
		last.Text, last.Joined = p.grow(last.Text, tok.Text), true
		p.putJoined(last, tok, edge)
		return true
	}
	// Each join lexes the text so far: a chain of them is charged for it.
	if !p.charge((len(last.Text)+len(tok.Text))/textPerLex, tok) {
		p.stack = nil
		return true
	}
	joined := last
	joined.Text += tok.Text
	toks, errs := lexer.Lex(joined.Text)
	if len(errs) != 0 || len(toks) != 2 { // it and the end marker
		if last.Kind == token.KindTick && tok.Kind != token.KindLParen {
			// "'v" with a use for v: its text makes no literal, nor a cast.
			p.errorf(last.File, last.Line, last.Character, "22.5.1", "malformed numeric literal %q", joined.Text)
		}
		return false
	}
	joined.Kind, joined.Joined = toks[0].Kind, true
	p.joining = nil // it holds the text before this
	joined.Demoted, joined.Nettype, joined.Drive = false, 0, 0
	if last.Kind == token.KindKeyword {
		p.designDepth = p.depthBefore
	}
	p.settle(&joined)
	p.trackDesignElement(joined, p.beforeLast())
	p.putJoined(joined, tok, edge)
	return true
}

// splitEdge is where the edge before tok, read from src, is written in the
// source itself: at a macro use, or at tok after one. It is nil for an edge in
// macro text or an actual argument.
func (p *preprocessor) splitEdge(tok *Token, src *tokenSource) *Token {
	if !src.charged {
		return tok
	}
	return p.plainUse
}

// putJoined puts joined, the token put last with tok joined to it, in its
// place, and reports the first edge of it that splits it.
func (p *preprocessor) putJoined(joined, tok Token, edge *Token) {
	if joined.InvokedFrom == nil {
		joined.MacroName, joined.InvokedFrom = tok.MacroName, tok.InvokedFrom
	}
	p.setLast(joined)
	if edge != nil && p.split == 0 {
		p.errorf(edge.File, edge.Line, edge.Character, "22.5.1", "") // endJoin
		p.split = len(p.errs)
	}
	p.plainUse = nil
}

// grow is text, that of the token put last, with s after it. A long one is
// grown in one buffer, so that a chain of joins costs what it adds, not the
// whole text each time.
func (p *preprocessor) grow(text, s string) string {
	if p.joining == nil {
		if len(text) < 2*longestKeyword {
			return text + s
		}
		p.joining = new(strings.Builder)
		p.joining.WriteString(text)
	}
	p.joining.WriteString(s)
	return p.joining.String()
}

// endJoin notes that the token put last has all of its text, which the error for
// it, if it is split, can now name.
func (p *preprocessor) endJoin() {
	if p.split != 0 {
		last, _ := p.last()
		p.errs[p.split-1].Message = fmt.Sprintf("token %q is split across the edge of a macro use", last.Text)
	}
	p.split, p.joining = 0, nil
}

// endsInBase reports whether s is a number that ends in its base, "32'd" or
// "'sh", so that its digits are still to come.
func endsInBase(s string) bool {
	i := strings.LastIndexByte(s, '\'')
	if i < 0 {
		return false
	}
	base := strings.TrimLeft(s[i+1:], "sS")
	return len(base) == 1 && strings.Contains("bBoOdDhH", base)
}

// partOfName reports whether tok, read from src, is part of an escaped
// identifier split at a paste: it is written in it, or is in the text of a macro
// use that is. White space ends the name, which joinName looks at.
func partOfName(tok Token, src *tokenSource) bool {
	return src.inName || tok.layout&inName != 0
}

// joinName makes the text of tok part of the escaped identifier put last, if
// that is still open: the text of a macro use in it is substituted like any
// other, up to its first white space, which ends the name (LRM 5.6.1, 22.5.1).
func (p *preprocessor) joinName(tok Token, gap bool) bool {
	last, ok := p.last()
	if !p.abut || gap || !ok || last.Text == "" || last.Text[0] != '\\' {
		return false
	}
	if tok.Kind == token.KindDirective {
		tok.Text = "`" + tok.Text
	}
	if !p.charge(len(tok.Text)/textPerStep, tok) {
		p.stack = nil
		return true
	}
	if strings.HasPrefix(tok.Text, `\`) {
		p.abut = false // white space ends this one, and so the name
	}
	last.Kind, last.Joined = token.KindIdent, true // a "\" alone was not one
	last.Text = p.grow(last.Text, tok.Text)
	p.setLast(last)
	return true
}

// putUse puts a macro use that is not expanded, or makes it part of the escaped
// identifier it is written in, which may hold any character.
func (p *preprocessor) putUse(tok Token, src *tokenSource) {
	if partOfName(tok, src) && p.joinName(tok, p.startUse(src, src.pos-1)) {
		return
	}
	p.put(tok)
}

// splitEscaped is def with each escaped identifier of its text that holds a
// paste split there. The lexer reads \inst_ pasted to NAME as one name, up to
// the white space that ends it (LRM 5.6.1), but in macro text a paste delimits
// tokens, so NAME is a use of the formal (LRM 22.5.1). mergeTokenPaste joins
// the parts again.
//
// A macro use in the actual of a part is expanded after that, as any is, and
// joined to the name by joinName. So is a use written after a paste in the
// identifier itself, with the arguments written there. One that is not after a
// paste, or not a macro, is only some of its characters; and in a macro without
// formals, an identifier with such a use is left whole, as slang has both.
//
// It reports false if the step budget is spent.
func (p *preprocessor) splitEscaped(def *macroDef, use Token) (*macroDef, bool) {
	holds := func(t *Token) bool {
		return t.Kind == token.KindIdent && t.Text[0] == '\\' && strings.Contains(t.Text, "``")
	}
	if !slices.ContainsFunc(def.body, func(t Token) bool { return holds(&t) }) {
		return def, true
	}
	if !p.charge(len(def.params), use) {
		return nil, false
	}
	formals := make(map[string]bool, len(def.params))
	for _, f := range def.params {
		formals[f.name] = true
	}
	var body []Token
	for i, t := range def.body {
		if !holds(&t) {
			t.layout = bodyLayout(def.body, i)
			body = append(body, t)
			continue
		}
		if !p.charge(len(t.Text)/textPerStep, use) {
			return nil, false
		}
		parts := splitName(t)
		if !p.charge(len(parts), use) {
			return nil, false // also if it stays whole: it was split to know
		}
		p.nameParts(formals, parts)
		if !def.isFunctionLike && slices.ContainsFunc(parts, func(part Token) bool { return part.Kind == token.KindDirective }) {
			parts = []Token{t}
		}
		parts[0].layout |= bodyLayout(def.body, i)
		body = append(body, parts...)
	}
	split := *def
	split.body = body
	return &split, true
}

// splitName is the parts of the escaped identifier t and the pastes between
// them, or t alone if a part is not whole tokens.
func splitName(t Token) []Token {
	name, rest, _ := strings.Cut(t.Text, "``")
	toks, errs := lexer.Lex("``" + rest)
	if len(errs) != 0 {
		return []Token{t}
	}
	first := t
	first.Text, first.layout = name, laid|openName
	if name == `\` {
		first.Kind = token.KindInvalid // unless a part follows it
	}
	out := []Token{first}
	at := t.Character + token.UTF16Len(name)
	for _, r := range toks {
		if r.Kind == token.KindMacroQuote || r.Kind == token.KindMacroEscQuote {
			return []Token{t}
		}
		if r.Kind == token.KindEOF {
			continue
		}
		part := t
		part.Kind, part.Text, part.Character, part.layout = r.Kind, r.Text, at+r.Character, laid|inName
		out = append(out, part)
	}
	return out
}

// nameParts makes each of the parts of an escaped identifier (splitName) that
// names nothing only characters of it, KindInvalid: a bracket or comma is none of
// an argument list, neither of a macro use in the actual beside it nor of one the
// identifier is an actual of. Those of the arguments of a use written in the
// identifier stay what they are.
func (p *preprocessor) nameParts(formals map[string]bool, parts []Token) {
	depth := 0
	takesArgs := false // the part before is a use that a "(" may follow
	for i := range parts {
		part := &parts[i]
		if depth > 0 || takesArgs && part.Kind == token.KindLParen {
			switch part.Kind {
			case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace, token.KindAttrOpen:
				depth++
			case token.KindRParen, token.KindRBrace, token.KindRBrack, token.KindAttrClose:
				depth--
			}
			takesArgs = false
			continue
		}
		takesArgs = false
		switch part.Kind {
		case token.KindPaste, token.KindIdent:
		case token.KindDirective:
			switch m, ok := p.lookup(part.Text); {
			case formals[part.Text]:
				takesArgs = true
			case ok:
				takesArgs = m.isFunctionLike
			case !p.isUse(part.Text):
				part.Kind, part.Text = token.KindInvalid, "`"+part.Text
			}
		default:
			part.Kind = token.KindInvalid
		}
	}
}

// inNameOnly reports whether tok is only characters of an escaped identifier
// (nameParts).
func inNameOnly(tok Token) bool {
	return tok.Kind == token.KindInvalid && tok.layout&inName != 0
}

// afterName is the token that tok, only characters of an escaped identifier
// (nameParts), is when that has ended before it, at white space in the text of
// an earlier part.
func afterName(tok Token) Token {
	if !inNameOnly(tok) {
		return tok
	}
	if toks, errs := lexer.Lex(tok.Text); len(errs) == 0 && len(toks) == 2 {
		tok.Kind, tok.Text = toks[0].Kind, toks[0].Text
	}
	return tok
}

// escapedFormal is the actual of the formal the escaped identifier text names:
// "\NAME " is the identifier NAME (LRM 5.6.1), and a formal is used as an
// identifier is (LRM 22.5.1). It is nil for any other text, and for an actual
// that is not one name: slang substitutes such an actual as it is, Verilator
// makes one escaped name of it, and the LRM does not say.
func escapedFormal(def *macroDef, argGroups [][]Token, text string) []Token {
	if text[0] != '\\' {
		return nil
	}
	k, actual := actualFor(def, argGroups, text[1:])
	if k < 0 || !actual || len(argGroups[k]) != 1 || argGroups[k][0].Kind != token.KindIdent {
		return nil
	}
	return argGroups[k]
}

// useOfFormal is what the use of the formal x, as "`x", stands for with the
// actual argToks: a formal is used in the macro text as an identifier is, the
// name of a macro use included, and the actual is substituted literally (LRM
// 22.5.1), so with P for x it is a use of P, written in this text. Any other
// first token names no macro: the actual is then what is left, and ok is false.
func useOfFormal(use Token, argToks []Token) (name Token, ok bool) {
	if len(argToks) == 0 || argToks[0].Kind != token.KindIdent && argToks[0].Kind != token.KindKeyword {
		return Token{}, false
	}
	use.Text, use.Joined = argToks[0].Text, true
	return use, true
}
