package preprocessor

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/token"
)

// macroDef is a stored define. params/isFunctionLike distinguish a
// function-like macro (define FOO(a,b) ...) from an object-like one
// (define WIDTH 8) -- object-like macros never populate params.
// body is every token of the replacement list exactly as written, still
// carrying whatever File/MacroName/InvokedFrom it already had from being
// read off the definition site (ordinarily just File set, since a
// define is read from a plain file/include source, not from inside
// another expansion) -- substitution and self-reference handling both
// happen at expansion time, not here.
type macroDef struct {
	name           string
	isFunctionLike bool
	params         []macroParam
	body           []Token
	// opens and closes are a new line at the start and the end of the text,
	// which no token of body shows (see logicalLine).
	opens, closes bool
	defFile       string
}

// macroParam is one formal parameter of a function-like macro. SV allows
// a default value (define FOO(a, b=1) ...), used when an invocation
// omits a trailing argument.
type macroParam struct {
	name        string
	hasDefault  bool
	defaultToks []Token
}

// handleDefine consumes a define directive: the macro name; then, only
// if a '(' immediately follows the name with no gap (see isAdjacent --
// the LRM's own rule for telling a function-like macro's parameter list
// apart from an object-like macro whose body simply starts with a
// literal "("), its parameter list; then its replacement-list body,
// which is every token on the same logical line, extended across a
// token.KindLineContinuation.
func (p *preprocessor) handleDefine(directiveTok Token, src *tokenSource) {
	nameTok, ok := p.peek(src)
	if ok && nextLine(directiveTok, nameTok, directiveTok.Line) {
		ok = false // what is on the next line is not the directive's to take
	} else if ok {
		src.pos++
	}
	// A keyword may name a macro: designs define "assert" and "assume" for
	// their own checks and use "`assert(x)", and a macro use is told from the
	// keyword by its backtick. A directive name is reported below.
	if !ok || (nameTok.Kind != token.KindIdent && nameTok.Kind != token.KindKeyword) {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.5.1", "define not followed by a macro name")
		return
	}

	if compilerDirectives[nameTok.Text] {
		p.errorf(nameTok.File, nameTok.Line, nameTok.Character, "22.5.1", "%q is a compiler directive and cannot be redefined as a macro", nameTok.Text)
	}
	var params []macroParam
	isFunctionLike := false
	bodyStartLine := nameTok.Line
	if next, ok := p.peek(src); ok && next.Kind == token.KindLParen && !gapAt(src, src.pos) {
		isFunctionLike = true
		src.pos++ // consume '('
		params, ok = p.parseMacroParams(directiveTok, src)
		if !ok {
			// The error is recorded and nothing is defined. A directive is
			// on one line (LRM 22.2), which a define extends only with a
			// backslash-newline (LRM 22.5.1), so the unclosed list is taken
			// to end with that logical line, and what follows is read as
			// source: "`define F(a, b" being typed must not take the rest of
			// the file with it.
			p.collectLogicalLine(directiveTok, src, nameTok.Line)
			return
		}
		if src.pos > 0 {
			bodyStartLine = src.toks[src.pos-1].Line // the line the closing ')' ended up on
		}
	}

	body := p.collectLogicalLine(directiveTok, src, bodyStartLine)
	p.note(nameTok.Text)
	p.macros = p.macros.set(nameTok.Text, &macroDef{
		name: nameTok.Text, isFunctionLike: isFunctionLike, params: params,
		body: body.toks, opens: body.opens, closes: body.closes, defFile: directiveTok.File,
	})
}

// parseMacroParams parses a define's parameter list, the caller having
// already consumed the opening '('. Each comma-separated group (see
// splitBalancedArgs) is either a bare parameter name or "name = default
// tokens". A list closed on a later line is read as it always was; one
// never closed reports false with src.pos still after the '('.
func (p *preprocessor) parseMacroParams(directiveTok Token, src *tokenSource) ([]macroParam, bool) {
	groups, closed := p.splitBalancedArgs(src)
	if !closed {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.5.1", "define parameter list missing closing ')'")
		return nil, false
	}
	if isEmptyParenGroups(groups) {
		return nil, true // FOO() -- zero parameters, not one blank one
	}

	params := make([]macroParam, 0, len(groups))
	for _, g := range groups {
		param, ok := parseParamGroup(g)
		if !ok {
			p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.5.1", "malformed macro parameter")
			continue
		}
		params = append(params, param)
	}
	return params, true
}

func parseParamGroup(group []Token) (macroParam, bool) {
	for i, tok := range group {
		if tok.Kind != token.KindAssign {
			continue
		}
		if i != 1 || group[0].Kind != token.KindIdent {
			return macroParam{}, false
		}
		layActual(group[i+1:])
		return macroParam{name: group[0].Text, hasDefault: true, defaultToks: group[i+1:]}, true
	}
	if len(group) == 1 && group[0].Kind == token.KindIdent {
		return macroParam{name: group[0].Text}, true
	}
	return macroParam{}, false
}

// collectLogicalLine consumes tokens from src, the arguments of directive,
// while they remain on startLine (or, in a macro expansion, on the line the
// macro text lays out: see nextLine), extending across any
// token.KindLineContinuation (dropped, not included in the result) -- used for a define's replacement list,
// which ends at the first real (non-continued) line break, or at end of
// input.
//
// A body with no continuation is the source's own tokens, a capped subslice of
// them, not a copy: a header's defines are read again for every file that
// includes it, from the tokens lexInclude keeps, and copying them was most of
// what preprocessing allocated. Nothing writes to a body (substitute copies
// what it takes), so sharing them is safe.
func (p *preprocessor) collectLogicalLine(directive Token, src *tokenSource, startLine int) logicalLine {
	start := src.pos
	if src.file != nil {
		if v, ok := src.file.bodies.Load(start); ok {
			l := v.(logicalLine)
			src.pos = l.end
			return l
		}
	}
	currentLine := startLine
	var out []Token // only once a continuation is met
	continued := false
	opens := false
	afterContinuation := false // an actual written with one, in an expansion
	for src.pos < len(src.toks) {
		tok := src.toks[src.pos]
		if tok.Kind == token.KindEOF {
			break
		}
		if tok.Kind == token.KindLineContinuation {
			if !continued {
				continued = true
				out = append(out, src.toks[start:src.pos]...)
			}
			// Counted from the continuation itself: a block comment before
			// it may span lines whose own backslashes it took as text.
			src.pos++
			opens = opens || len(out) == 0
			currentLine = tok.Line + 1
			afterContinuation = true
			continue
		}
		if nextLine(directive, tok, currentLine) && !(src.charged && afterContinuation) {
			break
		}
		afterContinuation = false
		if continued {
			out = append(out, tok)
		}
		src.pos++
	}
	if continued {
		l := logicalLine{toks: out, end: src.pos, opens: opens, closes: afterContinuation}
		if src.file != nil {
			// startLine is where the body starts, so the same index gives
			// the same body every time.
			src.file.bodies.Store(start, l)
		}
		return l
	}
	if src.pos == start {
		return logicalLine{}
	}
	return logicalLine{toks: src.toks[start:src.pos:src.pos]}
}

func (p *preprocessor) handleUndef(directiveTok Token, src *tokenSource) {
	nameTok, ok := p.next(src)
	if !ok || nameTok.Kind != token.KindIdent {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.5.2", "undef not followed by a macro name")
		return
	}
	p.note(nameTok.Text)
	p.macros = p.macros.delete(nameTok.Text)
}

// expandMacro expands one macro invocation: for a function-like macro,
// parses the invocation's argument list first (bailing, with the
// reference left literal, if no arguments follow at all or their list is
// never closed -- a malformed invocation); pushes the substituted body as a
// new token source, so the same main loop that dispatched this invocation
// processes the expansion too, including expanding any macro references
// left unexpanded inside a substituted argument (SV has no stringize/paste
// operators that would need an argument's literal, unexpanded text, so this
// deferred/lazy expansion -- rather than expanding arguments up front -- is
// simpler and behaviorally equivalent). The self-reference guard
// (p.expanding) is armed here and disarmed via the pushed source's onPop,
// once every token of this expansion has been consumed.
func (p *preprocessor) expandMacro(def *macroDef, invocationTok Token, src *tokenSource) {
	invocation := invocationTok // stable copy: &invocation outlives this call
	gap := p.startUse(src, src.pos-1)

	var argGroups [][]Token
	if def.isFunctionLike {
		next, ok := p.peek(src)
		if !ok || next.Kind != token.KindLParen {
			p.errorf(invocationTok.File, invocationTok.Line, invocationTok.Character,
				"22.5.1", "function-like macro %q referenced without arguments", def.name)
			p.putUse(invocationTok, src)
			return
		}
		open := src.pos
		src.pos++ // consume '('
		groups, closed := p.splitBalancedArgs(src)
		if !closed {
			// The use is passed through as written, as one without
			// arguments is, and the main loop reads on from its '(': the
			// list was never closed, so nothing marks where it was meant to
			// end, and the rest of the file must still reach the parser.
			p.errorf(invocationTok.File, invocationTok.Line, invocationTok.Character,
				"22.5.1", "unterminated argument list for macro %q", def.name)
			p.putUse(invocationTok, src)
			src.pos = open
			return
		}
		if !(isEmptyParenGroups(groups) && len(def.params) == 0) {
			argGroups = groups
		}
		if len(argGroups) > len(def.params) {
			// The too-FEW direction is already reported, by argFor falling
			// back to a parameter's default (or erroring when it has
			// none); without this the surplus arguments were simply
			// dropped, so "`define F(a) a" invoked as "`F(1,2)" expanded to
			// "1" with nothing said about the 2.
			p.errorf(invocationTok.File, invocationTok.Line, invocationTok.Character,
				"22.5.1", "macro %q invoked with %d arguments, expects %d", def.name, len(argGroups), len(def.params))
		}
	}

	toks, gapAfter, ok := p.substitute(def, argGroups, &invocation)
	if !ok {
		p.stack = nil // the step budget is spent: stop, as run does
		return
	}
	if len(toks) > 0 {
		// The text stands where the use stood (LRM 22.5.1), so its first
		// token has the white space, or the paste, that was before the use,
		// beside white space the text itself starts with.
		toks[0].layout = laid | toks[0].layout&(spaced|newline) | invocationTok.layout&pasted
		if gap {
			toks[0].layout |= spaced
		}
	}
	p.expanding[def.name] = true
	p.stack = append(p.stack, &tokenSource{
		toks:     toks,
		onPop:    func() { delete(p.expanding, def.name) },
		charged:  true,
		gapAfter: gapAfter,
		inName:   partOfName(invocationTok, src),
	})
}

// substitute builds a macro's expansion: a body token matching a
// parameter name is replaced by that argument's token slice verbatim
// (preserving whatever File/MacroName/InvokedFrom those argument tokens
// already carry -- correct for nested expansion, since an argument's
// true origin doesn't change by being substituted elsewhere); every
// other body token is tagged with this invocation. Once every parameter
// is substituted, mergeTokenPaste and mergeStringize resolve any paste
// (two adjacent backticks) or stringize (“ `" “) operator the body
// contained -- after substitution, not before, so pasting a and b uses
// their ACTUAL arguments, and “ `"x`" “ stringizes x's actual argument
// text, matching the LRM's "arguments are substituted before
// paste/stringize are evaluated" order.
//
// The tokens it is to copy are counted first and charged to the step
// budget, and substitute reports false, the budget spent and reported,
// without building anything if they go over it. The main loop charges only
// what it reads, so before this a formal used n times with an n-token actual
// built all n*n tokens, a slice grown step by step, before any was counted.
// An expanded token costs one step, to build it: the main loop does not
// charge reading it again (tokenSource.charged).
//
// Every token of the result has its layout: where the macro text has white
// space and new lines, which its position, in the text or in an actual, no
// longer says. gapAfter reports white space after the last one: a new line that
// ends the text, or what was before a formal replaced by nothing.
func (p *preprocessor) substitute(def *macroDef, argGroups [][]Token, invocation *Token) (toks []Token, gapAfter, ok bool) {
	def, ok = p.splitEscaped(def, *invocation)
	if !ok {
		return nil, false, false
	}
	size := expansionSize(def, argGroups)
	if !p.charge(size, *invocation) {
		return nil, false, false
	}
	for _, g := range argGroups {
		layActual(g)
	}
	expansion := make([]Token, 0, size)
	// carry is the white space before a formal replaced by nothing, which is
	// then before what follows it; at first, a new line that starts the text.
	var carry layout
	if def.opens {
		carry = spaced | newline
	}
	inString := false // between two `"
	lonePaste := -2   // the last paste kept that follows no other
	for i, bodyTok := range def.body {
		if bodyTok.Kind == token.KindPaste && spacedPaste(def.body, i) {
			// "localparam ``n``_x": white space beside a paste keeps the
			// tokens on that side apart, so this one joins nothing (LRM
			// 22.5.1: `` delimits without introducing white space, it does
			// not remove any that is written).
			continue
		}
		if def.isFunctionLike && bodyTok.Kind == token.KindIdent {
			if argToks, isParam := p.argFor(def, argGroups, bodyTok.Text, invocation); isParam {
				n := tickBefore(def.body, i, expansion)
				if n > 0 && len(argToks) > 0 && argToks[0].Kind == token.KindDirective {
					// A use is expanded first, and joinLast joins the two.
					expansion = appendActual(expansion[:n], argToks, laid|pasted)
					continue
				}
				if n > 0 && len(argToks) > 0 {
					// "'_V_": the tick and the actual's first token are
					// one token in the expanded text ("'{", "'1", "'hF").
					tick := expansion[n-1]
					tick.Text, tick.Joined = tick.Text+argToks[0].Text, true
					joined := relexPasted(tick)
					if !p.charge(len(joined)-1, *invocation) {
						return nil, false, false // more tokens than the size counted
					}
					expansion = append(expansion[:n-1], joined...)
					expansion = append(expansion, argToks[1:]...)
					continue
				}
				if lonePaste == i-1 {
					// No white space is beside a paste kept (spacedPaste).
					carry |= laid | bodyTok.layout&inName
				} else {
					carry |= bodyLayout(def.body, i)
				}
				if len(argToks) > 0 {
					expansion = appendActual(expansion, argToks, carry)
					carry = 0
				}
				continue
			}
			if argToks := escapedFormal(def, argGroups, bodyTok.Text); argToks != nil {
				expansion = appendActual(expansion, argToks, bodyLayout(def.body, i)|carry)
				carry = 0
				continue
			}
		}
		t := bodyTok
		t.MacroName = def.name
		t.InvokedFrom = invocation
		if bodyTok.Kind == token.KindDirective && def.isFunctionLike && !compilerDirectives[bodyTok.Text] {
			reported := len(p.errs)
			if argToks, isParam := p.argFor(def, argGroups, bodyTok.Text, invocation); isParam {
				carry |= bodyLayout(def.body, i)
				name, ok := useOfFormal(t, argToks)
				if ok {
					argToks = append([]Token{name}, argToks[1:]...)
					expansion = appendActual(expansion, argToks, carry)
					carry = 0
					continue
				}
				if t.layout&inName != 0 {
					// In an escaped name the backtick is one of its characters.
					if len(argToks) > 0 {
						t.Kind, t.Text, t.layout = token.KindInvalid, "`", carry
						expansion = appendActual(append(expansion, t), argToks, laid|inName)
						carry = 0
					}
					continue
				}
				if !inString && len(p.errs) == reported {
					p.errorf(invocation.File, invocation.Line, invocation.Character,
						"22.5.1", "%q is used as a macro name, but its argument is not one", bodyTok.Text)
				}
				if len(argToks) > 0 {
					expansion = appendActual(expansion, argToks, carry)
					carry = 0
				}
				continue
			}
		}
		if t.Kind == token.KindMacroQuote {
			inString = !inString
		}
		if t.Kind == token.KindPaste {
			if carry&spaced != 0 {
				continue // the formal it was written against is empty
			}
			t.layout = laid // spacedPaste found no white space before it
			if i == 0 || def.body[i-1].Kind != token.KindPaste {
				lonePaste = i
			}
		} else {
			t.layout = bodyLayout(def.body, i) | carry
		}
		carry = 0
		expansion = append(expansion, t)
	}
	merged, ok := mergeTokenPaste(expansion, p.isUse, func(n int) bool { return p.charge(n, *invocation) })
	if !ok {
		return nil, false, false
	}
	// White space before a last paste that joins nothing ends the text.
	for i := len(def.body) - 1; i > 0 && def.body[i].Kind == token.KindPaste; i-- {
		if gapBefore(def.body, i) {
			carry |= spaced
		}
	}
	out := mergeStringize(merged)
	for i, t := range out {
		// A tick the body wrote against a name that was not a formal
		// argument ("'q"): no argument completed it.
		// Likewise a tick joined to an argument that made no token of it.
		switch {
		case t.Kind != token.KindTick:
		case len(t.Text) > 1:
			p.errorf(t.File, t.Line, t.Character, "22.5.1", "malformed numeric literal %q", t.Text)
		case i+1 < len(out) && out[i+1].Kind == token.KindIdent && abuts(&t, &out[i+1]):
			p.errorf(t.File, t.Line, t.Character, "22.5.1", "malformed numeric literal %q", t.Text+out[i+1].Text)
		}
	}
	return out, def.closes || carry&spaced != 0, true
}

// expansionSize is how many tokens substitute copies into def's expansion:
// one for each body token, and a formal's actual (or default) for each use of
// it. Joining a tick to an actual's first token can change that by one or two.
func expansionSize(def *macroDef, argGroups [][]Token) int {
	n := 0
	for i, bodyTok := range def.body {
		if bodyTok.Kind == token.KindPaste && spacedPaste(def.body, i) {
			continue
		}
		if def.isFunctionLike && (bodyTok.Kind == token.KindIdent || bodyTok.Kind == token.KindDirective && !compilerDirectives[bodyTok.Text]) {
			if k, actual := actualFor(def, argGroups, bodyTok.Text); k >= 0 {
				if actual {
					n += len(argGroups[k])
				} else if def.params[k].hasDefault {
					n += len(def.params[k].defaultToks)
				}
				continue
			}
		}
		n++
	}
	return n
}

// tickBefore returns the length of expansion up to and including the tick
// written against the formal argument body[i], directly ("'v") or across a
// paste delimiter, or 0 if there is none.
func tickBefore(body []Token, i int, expansion []Token) int {
	n := len(expansion)
	if i >= 2 && body[i-1].Kind == token.KindPaste && !spacedPaste(body, i-1) {
		i, n = i-1, n-1 // step back over the paste, which joins nothing else
	}
	if i < 1 || n < 1 || body[i-1].Kind != token.KindTick || gapBefore(body, i) {
		return 0
	}
	return n
}

// spacedPaste reports whether the paste body[i] has white space between it
// and a neighbour in the macro definition. Body tokens keep their positions in
// the definition, so a gap between them is written white space.
func spacedPaste(body []Token, i int) bool {
	return (i > 0 && gapBefore(body, i)) || (i+1 < len(body) && gapBefore(body, i+1))
}

// mergeTokenPaste resolves every paste (two adjacent backticks,
// KindPaste) operator in toks: its immediate left and right neighbors (if
// any -- a paste at either end of the body, with nothing on that side, is
// simply dropped, per the LRM leaving it a no-op there) are merged into one
// token, spelled as the concatenation of their Text, positioned at the left
// neighbor's position (or the right neighbor's, if there is no left one).
// Pastes resolve left to right, so a chain of three pasted identifiers
// becomes "a"+"b" -> "ab", then "ab"+"c" -> "abc". LRM 22.5.1 gives no order
// for a chain; left to right is this tool's choice.
//
// It is one pass: what is settled goes to out, and a paste's left neighbor
// is the last token there. Rebuilding the slice once per paste, as this did,
// made a body of n pastes cost n*n tokens copied. A merge whose relexed
// pieces still hold a paste goes back in front of what is left to read
// (pending), so that paste is resolved next, as a rescan from the start
// would find it. A chain of pastes onto an identifier grows its text in one
// buffer (chain), not one new string per paste, which would again be n*n;
// any other chain (numbers pasted to numbers) makes a new string per paste.
//
// Relexing a pasted text can make many tokens of one (an escaped name
// pasted to a string literal holding words), which expansionSize did not
// count, and an expansion is read without further charge. So each token a
// relex makes beyond the one it replaces is charged as it is made, and
// mergeTokenPaste reports false, building no more, once charge does.
//
// A macro use is a token of its own beside a paste, which delimits lexical
// tokens, and a use in an actual argument is expanded only after substitution
// into the macro text (LRM 22.5.1). So a paste onto one, or of one, joins
// nothing here: the use and its neighbor are left without white space between
// them, and joinLast makes one token of the neighbor and the text the use gives.
// isUse says whether a name after a backtick is such a use. One that is not is
// the first part of a macro name, as UVM writes "m_uvm_" before a pasted TYPE.
func mergeTokenPaste(toks []Token, isUse func(name string) bool, charge func(n int) bool) ([]Token, bool) {
	if !slices.ContainsFunc(toks, isPaste) {
		return toks, true
	}
	out := make([]Token, 0, len(toks))
	var pending []Token // read before toks[i:]
	var closes commentCloses
	// merged is set while out's last token is one a paste made an
	// identifier (or macro use) of; chain, if not nil, is its text, which
	// the token gets back by flush.
	merged := false
	var chain []byte
	flush := func() {
		if chain != nil {
			out[len(out)-1].Text, out[len(out)-1].Joined = string(chain), true
			chain = nil
		}
	}
	i := 0
	// rest is what is left to read: pending, then toks[i:].
	restLen := func() int { return len(pending) + len(toks) - i }
	restAt := func(k int) Token {
		if k < len(pending) {
			return pending[k]
		}
		return toks[i+k-len(pending)]
	}
	skip := func(k int) {
		if k <= len(pending) {
			pending = pending[k:]
			return
		}
		i += k - len(pending)
		pending = nil
	}
	for restLen() > 0 {
		t := restAt(0)
		skip(1)
		if t.Kind != token.KindPaste {
			if t.layout&spaced == 0 && len(out) > 0 &&
				t.Kind != token.KindDirective &&
				(merged && identifierTail(t.Text) || t.layout&inName != 0 && strings.HasPrefix(out[len(out)-1].Text, `\`)) {
				// Written against the token the paste made, it is more of
				// it: the "K" of "4K" pasted to "size", or anything up to
				// the white space that ends an escaped name (LRM 5.6.1).
				if chain == nil {
					chain = []byte(out[len(out)-1].Text)
				}
				chain = append(chain, t.Text...)
				continue
			}
			flush()
			out = append(out, t)
			merged = false
			continue
		}
		haveLeft := len(out) > 0
		haveRight := restLen() > 0
		if haveRight && (isPaste(restAt(0)) || restAt(0).layout&spaced != 0) {
			// The next paste does the work of this one; and white space there
			// means that what the paste was written against is an empty
			// actual, so nothing stands beside it.
			continue
		}
		if merged && haveRight && restAt(0).Kind != token.KindDirective && identifierTail(restAt(0).Text) {
			// What the slow path below would do: an identifier with
			// identifier characters after it is still one, of the same kind
			// and at the same place.
			if chain == nil {
				chain = []byte(out[len(out)-1].Text)
			}
			chain = append(chain, restAt(0).Text...)
			skip(1)
			continue
		}
		flush()
		merged = false

		if haveLeft && haveRight && out[len(out)-1].Text == "/" && restAt(0).Text == "*" {
			// "/``* text *``/" pastes a comment together (common_cells'
			// synopsys pragmas): it and everything in it go.
			if end, ok := closes.after(toks, len(pending), i, restLen(), restAt); ok {
				out = out[:len(out)-1]
				skip(end)
				continue
			}
		}

		var left, right Token
		if haveLeft {
			left = out[len(out)-1]
			out = out[:len(out)-1] // folded into the merged token below
		}
		if haveRight {
			right = restAt(0)
			skip(1)
		}
		if !haveLeft && !haveRight {
			continue
		}
		if !haveLeft && right.Kind == token.KindDirective {
			// Nothing to join: it is a macro use as it stands, or, before
			// another paste, the first part of a macro name.
			out = append(out, right)
			continue
		}
		if haveLeft && haveRight && (right.Kind == token.KindDirective || left.Kind == token.KindDirective && isUse(left.Text)) {
			right.layout = laid | pasted | right.layout&inName
			out = append(out, left, right)
			continue
		}
		var pieces []Token
		base := left
		leftText, rightText := left.Text, right.Text
		if !haveLeft {
			base = right // no left neighbor: the right one gives position and kind
		}
		joined := base
		joined.Text = leftText + rightText
		joined.Joined = base.Joined || haveLeft && haveRight
		if looksLikeIdentifier(joined.Text) {
			// Pasting onto a macro use ("`m_``TYPE``_resize") names a
			// macro, which is then expanded; anything else is an
			// identifier.
			if !haveLeft || base.Kind != token.KindDirective {
				joined.Kind = token.KindIdent
			}
			pieces = []Token{joined}
			merged = true
		} else {
			// The name of no macro pasted to punctuation stays a macro use:
			// relex it with its backtick.
			if base.Kind == token.KindDirective {
				joined.Text = "`" + joined.Text
			}
			pieces = relexPasted(joined)
			fails := base.Kind == token.KindDirective && len(pieces) == 1 // the lexer does not take it
			// Characters of an escaped name after a use in it: joinName adds them.
			chars := !strings.HasPrefix(left.Text, `\`) && (inNameOnly(&left) || inNameOnly(&right))
			if haveLeft && haveRight && (startsAtTick(left, right) || fails || chars) || len(pieces) == 2 && pieces[0].Text == leftText && pieces[1].Text == rightText {
				// Nothing joined: each keeps the place it was written at. The
				// left may be the end of a use, so joinLast is to look again.
				right.layout = laid | pasted | right.layout&inName
				pieces = []Token{left, right}
			}
			if len(pieces) == 1 && haveLeft && left.layout&openName != 0 {
				pieces[0].Kind = token.KindIdent // a "\" alone was not one
			}
			if !charge(len(pieces) - 1) {
				return nil, false
			}
		}
		if slices.ContainsFunc(pieces, isPaste) {
			pending = append(pieces, pending...)
			merged = false
		} else {
			out = append(out, pieces...)
		}
	}
	flush()
	return out, true
}

// startsAtTick reports whether right, pasted to left, starts with a tick that
// is no part of left: a cast's, as "'" pasted between w and "(x)", or that of a
// literal whose digits come with the next paste. The lexer takes neither text
// alone. Only a size takes a base after it ("8" and "'h"), and an escaped name
// takes any text.
func startsAtTick(left, right Token) bool {
	return strings.HasPrefix(right.Text, "'") && !strings.HasPrefix(left.Text, `\`) &&
		(left.Kind != token.KindIntLiteral || right.Kind != token.KindIntLiteral)
}

// identifierTail reports whether s, put after an identifier, leaves it one
// (looksLikeIdentifier).
func identifierTail(s string) bool {
	for _, r := range s {
		if !(r == '_' || r == '$' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func isPaste(t Token) bool { return t.Kind == token.KindPaste }

// commentCloses finds, for mergeTokenPaste, the "*" pasted to "/" that closes
// a pasted comment. What it last found is kept: the searches start further on
// each time, so a body with many comment openers and no close is scanned once,
// not once per opener.
type commentCloses struct {
	from, at int // the original index searched from, and the close found (-1: none)
	searched bool
}

// after returns how many tokens of the rest (pending of length np, then
// toks[i:]; n in all, read by at) end at the "/" of the first "*" pasted to "/" that
// starts at the rest's second token or later.
func (c *commentCloses) after(toks []Token, np, i, n int, at func(int) Token) (int, bool) {
	closes := func(k int) bool {
		return at(k).Text == "*" && at(k+1).Kind == token.KindPaste && at(k+2).Text == "/"
	}
	k := 1
	for ; k < np && k+2 < n; k++ { // starting in pending: short, read directly
		if closes(k) {
			return k + 3, true
		}
	}
	if k+2 >= n {
		return 0, false
	}
	o := i + k - np // the original index the search goes on from
	if !c.searched || o < c.from || (c.at >= 0 && c.at < o) {
		c.searched, c.from, c.at = true, o, -1
		for j := o; j+2 < len(toks); j++ {
			if toks[j].Text == "*" && toks[j+1].Kind == token.KindPaste && toks[j+2].Text == "/" {
				c.at = j
				break
			}
		}
	}
	if c.at < 0 {
		return 0, false
	}
	return c.at - i + np + 3, true
}

// mergeStringize resolves every matched “ `" “ (KindMacroQuote) pair in
// toks into a single KindStringLiteral token positioned at the opening
// quote, whose text is a double-quoted rendering of whatever tokens fell
// between the pair: one space where the body has white space before a token
// (Token.layout), and none where it does not, so “ `"dir/file`" “ stays
// "dir/file" with arguments substituted (LRM 22.5.1). An unmatched
// trailing KindMacroQuote (no closing partner before the body ends) is
// treated as closing at end of input, same tolerant spirit as the rest of
// this package.
func mergeStringize(toks []Token) []Token {
	if !slices.ContainsFunc(toks, func(t Token) bool { return t.Kind == token.KindMacroQuote }) {
		return toks // most expansions: nothing to merge, and no copy to make
	}
	var out []Token
	for i := 0; i < len(toks); i++ {
		if toks[i].Kind != token.KindMacroQuote {
			out = append(out, toks[i])
			continue
		}

		open := toks[i]
		j := i + 1
		var inner []Token
		for j < len(toks) && toks[j].Kind != token.KindMacroQuote {
			inner = append(inner, toks[j])
			j++
		}

		// `""" makes a triple-quoted string, whose lines are kept.
		quote := strings.TrimPrefix(open.Text, "`")
		var text strings.Builder
		text.WriteString(quote)
		for _, t := range inner {
			switch {
			case len(quote) == 3 && t.layout&(newline|actualLine) != 0:
				text.WriteByte('\n')
			case t.layout&spaced != 0:
				// `" a`": the gap after the opening quote is kept too. Tokens
				// written without one stay together ("dummy_include.sv").
				text.WriteByte(' ')
			}
			if t.Kind == token.KindMacroEscQuote {
				text.WriteString(`\"`) // LRM 22.5.1: `\`" stands for \" in the string
				continue
			}
			text.WriteString(t.Text)
		}
		if j < len(toks) && len(inner) > 0 && toks[j].layout&spaced != 0 {
			// and so is the gap before the closing one
			if len(quote) == 3 && toks[j].layout&(newline|actualLine) != 0 {
				text.WriteByte('\n')
			} else {
				text.WriteByte(' ')
			}
		}
		text.WriteString(quote)

		str := open
		str.Kind = token.KindStringLiteral
		str.Text = text.String()
		out = append(out, str)

		i = j // if toks[j] is the closing KindMacroQuote, the loop's own i++ skips past it; if j reached the end, this just ends the loop
	}
	return out
}

// relexPasted splits a pasted token whose text is more than one token, as
// pasting "q" to ".value" makes "q.value" (LRM 22.5.1 pastes text, which is
// then read as source). Each piece keeps the pasted token's origin. Text that lexes as a
// single token is that token, and text that does not lex cleanly is left as it was.
func relexPasted(pasted Token) []Token {
	toks, errs := lexer.Lex(pasted.Text)
	if len(errs) != 0 {
		return []Token{pasted}
	}
	var out []Token
	var end Token // the piece before
	for _, t := range toks {
		if t.Kind == token.KindEOF {
			continue
		}
		if t.Line != 0 {
			return []Token{pasted}
		}
		piece := pasted
		piece.Kind, piece.Text = t.Kind, t.Text
		piece.Character += t.Character
		if len(out) > 0 {
			piece.layout = laid | pasted.layout&inName
			if line, char := endOf(&end); line != t.Line || char != t.Character {
				piece.layout |= spaced
			}
		}
		end = Token{Token: t}
		out = append(out, piece)
	}
	if len(out) < 2 {
		if len(out) == 1 && out[0].Text == pasted.Text {
			pasted.Kind = out[0].Kind // "$" pasted to "display" is a system name
		}
		return []Token{pasted}
	}
	return out
}

// looksLikeIdentifier reports whether s is spelled like a plain SV
// identifier (LRM Annex A's [a-zA-Z_][a-zA-Z0-9_$]*) -- used to decide
// whether a pasted token should become KindIdent (the overwhelmingly
// common case, e.g. pasting two identifier fragments into a longer name)
// or keep its left operand's original kind (e.g. pasting onto a number,
// which this package doesn't attempt to re-lex into a new numeric
// literal).
func looksLikeIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
		case i > 0 && (r >= '0' && r <= '9' || r == '$'):
		default:
			return false
		}
	}
	return true
}

// actualFor is the index of the formal named paramName, -1 if there is none,
// and whether its actual is given: if not, the default, if any, is used. An
// actual that is empty or white space only takes the default too (LRM
// 22.5.1): "`D()" and "`D(, 3)".
func actualFor(def *macroDef, argGroups [][]Token, paramName string) (int, bool) {
	for i, param := range def.params {
		if param.name == paramName {
			return i, i < len(argGroups) && !(param.hasDefault && onlySpace(argGroups[i]))
		}
	}
	return -1, false
}

func (p *preprocessor) argFor(def *macroDef, argGroups [][]Token, paramName string, invocation *Token) ([]Token, bool) {
	if i, actual := actualFor(def, argGroups, paramName); i >= 0 {
		param := def.params[i]
		if actual {
			return argGroups[i], true
		}
		if param.hasDefault {
			// The default is part of the macro's definition, so a use in it
			// is a use within this expansion (LRM 22.5.1): without the
			// origin, "`define D(x=`Q) x" with "`define Q `D()" would
			// expand without end.
			out := make([]Token, len(param.defaultToks))
			for i, t := range param.defaultToks {
				t.MacroName, t.InvokedFrom = def.name, invocation
				out[i] = t
			}
			return out, true
		}
		p.errorf(invocation.File, invocation.Line, invocation.Character,
			"22.5.1", "macro %q invoked without required argument %q", def.name, paramName)
		return nil, true
	}
	return nil, false
}

// onlySpace reports whether an actual argument has no token.
func onlySpace(toks []Token) bool { return len(toks) == 0 }
