package parser

import (
	"maps"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseFunction parses a function declaration: [lifetime] [return-type]
// name(args); ... endfunction. isPrototype tells it not to expect a body
// at all -- extern and DPI-import functions are grammatically distinct
// declarations with no possible body, not detected by "is there a ';'
// right after the argument list", which is present either way (an
// ordinary function's ANSI-style header ends in ';' too, before its
// real body starts; only the caller, having seen "extern" or a DPI
// import string literal, actually knows which case this is). Return
// type follows the exact same implicit-vs-explicit ambiguity ports/
// parameters/variables do ("function foo(...)" vs "function int
// foo(...)"), resolved by the same parseTypeAndName -- except for the
// class constructor, "function new(...);", where "new" is SV's one
// genuinely dual-role keyword: reserved everywhere else (the new
// operator), but the mandatory, typeless constructor name here.
// parseTypeAndName's final step requires a plain identifier and would
// reject "new" outright (it's lexed as a keyword, not an identifier),
// so that case is special-cased before delegating to it.
func (p *parser) parseFunction(isPrototype bool) (ast.Decl, bool) {
	p.advance() // "function"
	override, final := p.overrideSpecifiers()
	lifetime := ""
	if p.peek().Text == "automatic" || p.peek().Text == "static" {
		lifetime = p.advance().Text
		if t := p.peek(); t.Text == "automatic" || t.Text == "static" {
			p.errorf(t, "13.4.2", "a subroutine has one lifetime")
		}
	}

	var returnType ast.Type
	var nameTok preprocessor.Token
	var ok bool
	if p.peek().Kind == token.KindKeyword && p.peek().Text == "new" {
		nameTok, ok = p.advance(), true
	} else {
		returnType, nameTok, ok = p.parseTypeAndName()
	}
	if !ok {
		return nil, false
	}
	nameTok, iface := p.interfaceQualifier(nameTok)
	nameTok, scope := p.resolveQualifiedName(nameTok)
	p.defaultArgs = false
	args := p.parseArgList(isPrototype)
	if p.defaultArgs && nameTok.Text != "new" {
		p.errorf(nameTok, "8.7", "only a constructor takes \"default\" in its arguments")
	}

	fn := &ast.Function{DefaultArgs: p.defaultArgs, Override: override, Final: final, Interface: iface, Scope: scope, Name: nameTok.Text, ReturnType: returnType, Args: args, Prototype: isPrototype, Lifetime: lifetime}
	fn.Position = p.namePosition(nameTok)

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "13.4", "expected ';' after function signature")
	}

	if isPrototype {
		fn.EndLine, fn.EndCharacter = endOfName(nameTok)
		return fn, true
	}

	bodyStart := p.pos
	end, found := p.skipBody("endfunction")
	var extra []ast.Arg
	var suppressed []Error
	fn.Decls, fn.Stmts, extra, suppressed = p.parseSubroutineBody(p.toks[bodyStart:p.pos])
	if fn.Name == "new" {
		p.checkChaining(fn.Stmts)
	}
	fn.Args = append(fn.Args, extra...)
	p.suppressed = append(p.suppressed, suppressed...)
	fn.EndLine, fn.EndCharacter = end.Line, end.Character
	if found {
		p.advance() // "endfunction"
		p.skipEndLabel(fn.Name)
	}
	return fn, true
}

// parseTask mirrors parseFunction, minus a return type -- tasks never
// have one.
func (p *parser) parseTask(isPrototype bool) (ast.Decl, bool) {
	p.advance() // "task"
	override, final := p.overrideSpecifiers()
	lifetime := ""
	if p.peek().Text == "automatic" || p.peek().Text == "static" {
		lifetime = p.advance().Text
		if t := p.peek(); t.Text == "automatic" || t.Text == "static" {
			p.errorf(t, "13.3.1", "a subroutine has one lifetime")
		}
	}

	nameTok, ok := p.expectIdent("13.3")
	if !ok {
		return nil, false
	}
	nameTok, iface := p.interfaceQualifier(nameTok)
	nameTok, scope := p.resolveQualifiedName(nameTok)
	args := p.parseArgList(isPrototype)

	task := &ast.Task{Override: override, Final: final, Interface: iface, Scope: scope, Name: nameTok.Text, Args: args, Prototype: isPrototype, Lifetime: lifetime}
	task.Position = p.namePosition(nameTok)

	if p.peek().Kind == token.KindSemi {
		p.advance()
	} else {
		p.errorf(p.peek(), "13.3", "expected ';' after task signature")
	}

	if isPrototype {
		task.EndLine, task.EndCharacter = endOfName(nameTok)
		return task, true
	}

	bodyStart := p.pos
	end, found := p.skipBody("endtask")
	var extra []ast.Arg
	var suppressed []Error
	task.Decls, task.Stmts, extra, suppressed = p.parseSubroutineBody(p.toks[bodyStart:p.pos])
	task.Args = append(task.Args, extra...)
	p.suppressed = append(p.suppressed, suppressed...)
	task.EndLine, task.EndCharacter = end.Line, end.Character
	if found {
		p.advance() // "endtask"
		p.skipEndLabel(task.Name)
	}
	return task, true
}

// overrideSpecifiers consumes ":initial" or ":extends", and ":final".
func (p *parser) overrideSpecifiers() (override string, final bool) {
	for p.peek().Kind == token.KindColon {
		at := p.peekAt(1)
		switch {
		case (at.Text == "initial" || at.Text == "extends") && override == "" && !final:
			override = at.Text
		case at.Text == "final" && !final:
			final = true
		default:
			p.errorf(at, "8.20", "unexpected %s after ':'", describeTok(at))
		}
		p.advance()
		p.advance()
	}
	return override, final
}

// interfaceQualifier splits "p.name" (LRM 25.7), nameTok being "p".
func (p *parser) interfaceQualifier(nameTok preprocessor.Token) (preprocessor.Token, string) {
	if p.peek().Kind != token.KindDot {
		return nameTok, ""
	}
	p.advance() // "."
	if name, ok := p.expectIdent("25.7"); ok {
		return name, nameTok.Text
	}
	return nameTok, ""
}

// resolveQualifiedName checks for a "::" immediately after a
// function/task's parsed name -- an out-of-class method body matching an
// extern prototype declared inside a class, e.g. "function void
// foo::bar(); ... endfunction" (mirrors sigils's own internal/sv/scan.go,
// which already handles this exact pattern for its own goto-definition/
// declaration support). If present, consumes the "::" and the real name
// that follows, returning that as the effective name. The class
// qualifier itself isn't retained -- ast.Function/Task have no field for
// it in the name; it is returned separately and recorded as Scope on the
// Function/Task/Constraint, so a definition "C::m" is not mistaken for a
// free subroutine "m". Unifying it with its class's extern prototype is the
// semantic layer's job.
func (p *parser) resolveQualifiedName(nameTok preprocessor.Token) (preprocessor.Token, string) {
	if p.peek().Kind != token.KindColonColon {
		return nameTok, ""
	}
	p.advance() // "::"
	if p.peek().Kind == token.KindKeyword && p.peek().Text == "new" {
		// An out-of-block constructor, "function C::new(...)" (LRM 8.24).
		return p.advance(), nameTok.Text
	}
	if realName, ok := p.expectIdent("8.24"); ok {
		return realName, nameTok.Text
	}
	return nameTok, ""
}

// parseDPIImport parses 'import "DPI-C" [context|pure] [c_name =]
// function|task ...;' (LRM 35.4), the cursor on "import". Always a prototype.
// The property is consumed and not kept.
func (p *parser) parseDPIImport() (ast.Decl, bool) {
	p.advance() // "import"
	if spec := p.advance(); spec.Text != `"DPI-C"` && spec.Text != `"DPI"` {
		p.errorf(spec, "35.5", "a DPI import names the language \"DPI-C\", not %s", spec.Text)
	}
	property := ""
	if p.peek().Text == "context" || p.peek().Text == "pure" {
		property = p.advance().Text
	}
	cname := ""
	if p.peekAt(1).Kind == token.KindAssign {
		cname = p.advance().Text
		p.advance() // "="
	}
	switch p.peek().Text {
	case "function":
		d, ok := p.parseFunction(true)
		if f, isFunc := d.(*ast.Function); isFunc {
			f.CName = cname
			f.DPIImport = true
			if property == "pure" {
				// A pure function's result depends on its inputs alone (LRM 35.5.2).
				if void := f.ReturnType.Name == "void"; void {
					p.errorf(p.peek(), "35.5.2", "a pure DPI function returns a value")
				}
				for i := range f.Args {
					if d := f.Args[i].Direction; d == ast.DirOutput || d == ast.DirInout {
						p.errorf(p.peek(), "35.5.2", "a pure DPI function has input arguments only")
						break
					}
				}
			}
		}
		return d, ok
	case "task":
		if property == "pure" {
			p.errorf(p.peek(), "35.5.2", "a DPI task cannot be pure")
		}
		d, ok := p.parseTask(true)
		if t, isTask := d.(*ast.Task); isTask {
			t.CName = cname
			t.DPIImport = true
		}
		return d, ok
	}
	p.errorf(p.peek(), "35.4", "expected function or task after DPI import")
	return nil, false
}

// parseArgList parses a function/task's argument list, identical in
// shape and splitting strategy to parsePortEntry's port list (ports.go)
// -- SplitBalancedArgs first, then each already-isolated group parsed
// independently.
func (p *parser) parseArgList(isPrototype bool) []ast.Arg {
	if p.peek().Kind != token.KindLParen {
		return nil
	}
	p.advance() // '('

	groups, newPos, closed := preprocessor.SplitBalancedArgs(p.toks, p.pos)
	p.pos = newPos
	if !closed {
		p.errorf(p.peek(), "13.3, 13.4", "unterminated argument list")
	}
	if isEmptyGroups(groups) {
		return nil
	}

	var args []ast.Arg
	for _, group := range groups {
		if len(group) == 1 && group[0].Text == "default" {
			p.defaultArgs = true
			continue
		}
		if arg, ok := p.parseArgEntry(group, isPrototype); ok {
			args = append(args, arg)
		}
	}
	return args
}

// parseArgEntry parses one formal argument. In a prototype (LRM 13.4, 13.5.2,
// 35.4) the name may be left out, "extern function void f(logic);": Annex A.2.7
// footnote 28 makes that illegal everywhere else. Only a built-in data type
// can stand alone, since a lone identifier is the argument's own name.
func (p *parser) parseArgEntry(group []preprocessor.Token, isPrototype bool) (ast.Arg, bool) {
	sub := p.newSubParser(group)
	isConst := false
	if sub.peek().Text == "const" && sub.peekAt(1).Text == "ref" {
		sub.advance() // "const ref" (LRM 13.5.2)
		isConst = true
	}
	dir, isVar := sub.consumeDirectionVar()
	static := dir == ast.DirRef && !isVar && sub.peek().Text == "static" // "ref var static" is not in the grammar
	if static {
		sub.advance()
	}
	// "[ const ] ref [ static ] [ var ]" and a bare "var" both put the optional
	// var last (LRM Annex A.2.7 tf_port_item), after the static or alone when
	// the direction is inherited from the previous argument.
	varAt := sub.pos // where an unnamed prototype type is read from, "var" included
	if isVar {
		varAt--
	}
	if !isVar && sub.peek().Text == "var" && (dir == ast.DirUnspecified || static) {
		isVar = true
		sub.advance()
	}

	if isPrototype {
		// "input" alone is a direction with an implicit type and no name.
		t, ok := ast.Type{}, (dir != ast.DirUnspecified || isVar) && sub.pos == len(sub.toks)
		if !ok {
			t, ok = p.newSubParser(sub.toks[varAt:]).unnamedPrototypeType()
		}
		if ok {
			arg := ast.Arg{Static: static, Direction: dir, Const: isConst, Type: t}
			arg.Position = p.namePosition(group[0])
			return arg, true
		}
	}

	if !isPrototype {
		// Only a prototype may leave the name out (LRM 13.3, Annex A.2.7
		// footnote 28). Say so, rather than what the generic parse would.
		probe := p.newSubParser(sub.toks[sub.pos:])
		_, ok := probe.unnamedPrototypeType()
		if !ok && isVar && probe.peek().Kind == token.KindLBrack {
			probe.parseDims() // "var [3:0]": an implicit type of packed dimensions, and no name
			ok = probe.pos == len(probe.toks)
		}
		if ok || ((dir != ast.DirUnspecified || isVar) && sub.pos == len(sub.toks)) {
			p.errorf(group[0], "13.3", "an argument needs a name, which only a prototype may leave out")
			return ast.Arg{}, false
		}
	}

	typ, nameTok, ok := sub.parseTypeAndName()
	if !ok {
		p.mergeErrors(sub)
		return ast.Arg{}, false
	}

	arg := ast.Arg{Static: static, Direction: dir, Const: isConst, Type: typ, Name: nameTok.Text}
	arg.Position = p.namePosition(nameTok)
	arg.UnpackedDims = sub.parseDims()
	if sub.peek().Kind == token.KindAssign {
		eq := sub.advance()
		value := sub.remainingTokens()
		arg.DefaultExpr = deferSpan(value)
		sub.requireValue(eq, value)
	} else if sub.pos < len(sub.toks) {
		// Same trailing-garbage backstop as parsePortEntry/
		// parseVariableDeclarator -- anything left unconsumed here isn't
		// a '[' or '=', so it's malformed and would otherwise vanish
		// silently.
		p.errorf(sub.peek(), "13.3, 13.4", "unexpected trailing tokens after argument %q", nameTok.Text)
	}
	p.mergeErrors(sub)
	return arg, true
}

// blockOpenKeywords/blockCloseKeywords are the block-delimiter keyword
// pairs that can appear inside a function/task body -- tracked via one
// combined depth counter (mirroring the preprocessor's own combined-
// depth simplification in SplitBalancedArgs) since skipBody only needs
// to find the matching endfunction/endtask, never to validate which
// specific pair opened or closed. "randcase" closes via "endcase" the
// same as "case"/"casex"/"casez" (and, like them, has no block label of
// its own to skip).
// caseOpenKeywords are the case-family openers alone -- the subset of
// blockOpenKeywords that "endcase" closes.
var caseOpenKeywords = map[string]bool{"case": true, "casex": true, "casez": true, "randcase": true}

var blockOpenKeywords = func() map[string]bool {
	m := map[string]bool{"begin": true, "fork": true}
	maps.Copy(m, caseOpenKeywords)
	return m
}()
var blockCloseKeywords = map[string]bool{"end": true, "join": true, "join_any": true, "join_none": true, "endcase": true}

// isWaitOrDisableFork reports whether tok ("wait"/"disable") is
// immediately followed by "fork" -- the standalone "wait fork;"/
// "disable fork;" statements (LRM 9.6.1, 9.6.3), which have nothing to do
// with the fork/join block-delimiter pair skipBody/skipProceduralConstruct
// otherwise track via blockOpenKeywords/blockCloseKeywords. Neither of
// those maps, which key purely off a token's own text, can tell this
// "fork" apart from a real block-opening one -- doing so needs the
// PRECEDING token too. Without this check, "wait fork;"/"disable fork;"
// increments depth for a "fork" with no matching "join" ever coming,
// running the scan to end of file and silently dropping every
// declaration after it.
func isWaitOrDisableFork(text string, next preprocessor.Token) bool {
	return (text == "wait" || text == "disable") && next.Kind == token.KindKeyword && next.Text == "fork"
}

// skipBody consumes a function/task's body to find where it ends, without
// interpreting what is inside: the caller parses the consumed tokens
// afterwards with parseSubroutineBody, so the extent (and with it recovery)
// does not depend on the statement grammar.
// It returns the token it stopped at, left unconsumed, and whether that
// token is endKeyword ("endfunction"/"endtask") itself: false means the
// body ran out before its own terminator (end of file, or an enclosing
// construct's end keyword), so the caller must not consume it.
func (p *parser) skipBody(endKeyword string) (preprocessor.Token, bool) {
	depth := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, endClause(endKeyword), "unexpected end of file, expected %s", endKeyword)
			return tok, false
		}
		if tok.Kind == token.KindKeyword && isEndKeyword(tok.Text) {
			// Checked at ANY depth, deliberately. A container or
			// subroutine end keyword can never legally appear inside a
			// begin/fork/case, so reaching one means the block nesting is
			// already broken -- almost always an unclosed "begin", the
			// single most common mid-edit state there is. Gating this on
			// depth zero, like the other stop conditions, would leave
			// depth stuck above zero with nothing able to lower it again,
			// so the scan would run to end of file and every declaration after
			// this one would silently vanish from the parse result. Same
			// failure isWaitOrDisableFork already prevents for "wait
			// fork;", generalized.
			if tok.Text != endKeyword {
				p.errorf(tok, endClause(endKeyword), "expected %s before %q", endKeyword, tok.Text)
				return tok, false // left unconsumed: it belongs to an enclosing construct
			}
			if depth > 0 {
				p.errorf(tok, endClause(endKeyword), "expected \"end\" before %q", tok.Text)
			}
			return tok, true
		}
		if p.atModuleItem(true) {
			p.errorf(tok, endClause(endKeyword), "expected %s before %q", endKeyword, tok.Text)
			return tok, false
		}
		if tok.Kind == token.KindKeyword {
			if tok.Text == "randsequence" && p.hasEndsequence() {
				// Delimited by endsequence; the "join" of "rand join" inside
				// closes nothing (LRM 18.17).
				p.skipToKeyword("endsequence", nil)
				continue
			}
			if isWaitOrDisableFork(tok.Text, p.peekAt(1)) {
				p.advance() // "wait"/"disable"
				p.advance() // "fork"
				continue
			}
			switch {
			case blockOpenKeywords[tok.Text]:
				depth++
			case blockCloseKeywords[tok.Text]:
				if depth > 0 {
					depth--
				}
			}
		}
		p.advance()
	}
}

// skipProceduralConstruct consumes one `initial`/`always`/`always_comb`/
// `always_ff`/`always_latch`/`final` construct's statement (the keyword
// itself already consumed by the caller) to find where it ends, without
// interpreting it (the callers parse the consumed tokens afterwards, same
// division of labour as skipBody), but with no single terminating end-keyword the way a
// function/task body has: it ends at a ';' at depth zero (a single
// statement, e.g. "initial $display(...);") or at the matching close of
// an opening begin/fork/case (a block, e.g. "initial begin ... end"),
// tracking both `( { [ nesting (so a for-loop header's own ';'s, or a
// call's argument list, don't look like the statement's terminator) and
// block-keyword depth (reusing blockOpen/blockCloseKeywords) in the same
// pass. Once a statement/block at depth zero completes, continueAfterStatement
// checks for a trailing "while (cond);" (a do-while's own terminator,
// LRM 12.7.6 -- the do-while's body, a single statement or begin/end
// block, is otherwise indistinguishable from any other statement/block at
// the point this reaches depth zero again) and/or a following "else" (an
// if/else chain's next branch), continuing to skip those as part of the
// same construct rather than returning and leaving them dangling at
// container scope, where they'd otherwise misparse as their own bad
// declaration.
//
// If the real terminator is missing entirely, the scan records the same
// "unexpected end of file" error skipBody does, rather than silently
// deleting every following declaration from the parse result. Similarly, a keyword that plausibly starts a new
// declaration (isDeclBoundaryKeyword) reached at depth zero is treated
// as a sign the real terminator was skipped over already: an error is
// recorded and the scan stops immediately, the boundary token itself
// left UNCONSUMED so parseBody's own dispatch loop parses it fresh as
// its own declaration next, instead of it being silently swallowed as
// more of this one. A builtin type keyword immediately followed by "'"
// is excluded (isTypeCastKeyword) -- an "int'(x)"-style cast (LRM
// 6.24.1) is ordinary, legal expression content that this scan does not
// interpret, not a sign the next declaration has begun. The keyword immediately
// following the already-consumed initial/always*/final/assign/assert/
// assume/cover/restrict keyword is exempted too (atStatementStart) --
// LRM 10.4.1/16.14 permit a procedural continuous assignment or
// concurrent assertion as a construct's own single, un-begin/end-wrapped
// statement (e.g. "initial assign x = y;"), so that one keyword is
// unambiguously part of THIS construct, not a new one starting; a
// decl-boundary keyword reappearing any deeper into an unwrapped single
// statement (e.g. a bare if/else with a nested "assign" in each branch)
// isn't similarly protected: the scan is deliberately blind to if/else
// structure, so a construct split off this way is handed back by
// giveBackElse or reported as a missing terminator.
func (p *parser) skipProceduralConstruct() {
	blockDepth := 0
	parenDepth := 0
	atStatementStart := true
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "9.2", "unexpected end of file, expected ';'")
			return
		}
		if !atStatementStart && blockDepth == 0 && parenDepth == 0 && startsNamedItem(p.toks, p.pos) {
			p.errorf(tok, "9.2", "expected ';' before %q", tok.Text)
			return
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrack, token.KindLBrace, token.KindTickLBrace:
			parenDepth++
		case token.KindRParen, token.KindRBrack, token.KindRBrace:
			if parenDepth > 0 {
				parenDepth--
			}
		case token.KindKeyword:
			if isEndKeyword(tok.Text) || outsideBrackets[tok.Text] || !atStatementStart && p.atModuleItem(true) {
				// Checked before the depth-gated branches below, and at
				// any depth -- see skipBody for why. "endcase" is not an
				// isEndKeyword, so the blockCloseKeywords branch still
				// owns it.
				if blockDepth > 0 {
					p.errorf(tok, "9.2", "expected \"end\" before %q", tok.Text)
				} else {
					p.errorf(tok, "9.2", "expected ';' before %q", tok.Text)
				}
				return
			}
			if tok.Text == "randsequence" && p.hasEndsequence() {
				p.skipToKeyword("endsequence", nil)
				if blockDepth == 0 && parenDepth == 0 {
					if p.continueAfterStatement() {
						atStatementStart = true
						continue
					}
					return
				}
				atStatementStart = false
				continue
			}
			if isWaitOrDisableFork(tok.Text, p.peekAt(1)) {
				p.advance() // "wait"/"disable"
				p.advance() // "fork"
				atStatementStart = false
				continue
			}
			if blockOpenKeywords[tok.Text] {
				blockDepth++
				p.advance()
				if tok.Text == "begin" || tok.Text == "fork" {
					// "begin : label" / "fork : label" -- a named block
					// (LRM 9.3.1), the same "block identifiers" feature as
					// skipEndLabel handles for containers/functions/tasks,
					// just introduced BEFORE the block's contents here
					// instead of after. "case"/"casex"/"casez"/"randcase"
					// have no such label.
					p.skipEndLabel("")
				}
				atStatementStart = false
				continue
			} else if blockCloseKeywords[tok.Text] {
				if blockDepth > 0 {
					blockDepth--
					p.advance()
					if tok.Text != "endcase" {
						// "end : label" / "join[_any|_none] : label" --
						// closing half of the same named-block feature;
						// "endcase" has no label to match.
						p.skipEndLabel("")
					}
					if blockDepth == 0 && parenDepth == 0 {
						if p.continueAfterStatement() {
							atStatementStart = true
							continue
						}
						return
					}
					atStatementStart = false
					continue
				}
			} else if !atStatementStart && blockDepth == 0 && parenDepth == 0 &&
				isDeclBoundaryKeyword(tok.Text) && !isTypeCastKeyword(tok, p.peekAt(1)) &&
				!p.isProceduralAssign(tok) {
				p.errorf(tok, "9.2", "expected ';' before %q", tok.Text)
				return
			}
		case token.KindSemi:
			if blockDepth == 0 && parenDepth == 0 {
				p.advance()
				if p.continueAfterStatement() {
					atStatementStart = true
					continue
				}
				return
			}
		}
		atStatementStart = false
		p.advance()
	}
}

// isProceduralAssign reports whether the "assign" under the cursor is a
// procedural continuous assignment (LRM 10.6.1), or the "assert", "assume",
// "cover" or "restrict" an immediate assertion statement starts (LRM 16.3),
// rather than the start of the next module item. It is one when it follows a token that can only introduce a
// statement: the "else" of an if, the ")" of an if, while or event control, a
// ":" of a case item or block label, or a "begin"/"fork". After a missing ';'
// the token before the next item is a name or a literal, never these.
func (p *parser) isProceduralAssign(tok preprocessor.Token) bool {
	switch tok.Text {
	case "assign", "assert", "assume", "cover", "restrict":
		// "assert" and its kin begin an immediate assertion statement here
		// ("always @(posedge clk) assert (a);"), not the next module item.
	default:
		return false
	}
	if p.pos == 0 {
		return false
	}
	prev := p.toks[p.pos-1]
	switch prev.Kind {
	case token.KindColon:
		return true
	case token.KindRParen:
		return p.closesStatementHeader()
	case token.KindKeyword:
		return prev.Text == "else" || prev.Text == "begin" || prev.Text == "fork"
	case token.KindMul, token.KindIdent, token.KindIntLiteral:
		// "always @* assert (a);", "@clk assert (a);", "#5 assert (a);": the
		// end of an event or delay control that has no parentheses (LRM 9.4).
		if p.pos >= 2 {
			before := p.toks[p.pos-2].Kind
			return before == token.KindAt || (prev.Kind == token.KindIntLiteral && before == token.KindHash)
		}
	}
	return false
}

// closesStatementHeader reports whether the ")" just consumed ends the header
// of an if, while, for, repeat, foreach or wait, or an event control: the
// parenthesis whose matching "(" follows one of those.
func (p *parser) closesStatementHeader() bool {
	i := p.openParen(p.pos - 1)
	if i <= 0 {
		return false
	}
	before := p.toks[i-1]
	if before.Kind == token.KindAt {
		return true
	}
	if before.Kind != token.KindKeyword {
		return false
	}
	switch before.Text {
	case "if", "while", "for", "repeat", "foreach", "wait":
		return true
	case "property", "sequence":
		// "assert property (p) assert (a);": the action block of a
		// concurrent assertion may hold an immediate assertion (LRM
		// 16.14.1), which a concurrent one may not.
		if next := p.peekAt(0); i >= 2 && !(p.peekAt(1).Kind == token.KindKeyword && (p.peekAt(1).Text == "property" || p.peekAt(1).Text == "sequence")) &&
			(next.Text == "assert" || next.Text == "assume" || next.Text == "cover") {
			switch p.toks[i-2].Text {
			case "assert", "assume", "cover":
				return true
			}
		}
	}
	return false
}

// openParen is the index of the "(" that the ")" at index j closes, or -1 if
// it closes none (or is no ")"). The pairs are found in one pass over the
// tokens, the first time one is asked for: looking back from each ")" in
// turn cost the square of the file's length on damaged input, a long run of
// unmatched ")" each followed by "assert".
func (p *parser) openParen(j int) int {
	if p.opens == nil {
		p.opens = make([]int32, len(p.toks))
		var stack []int32
		for k, t := range p.toks {
			p.opens[k] = -1
			switch t.Kind {
			case token.KindLParen:
				stack = append(stack, int32(k))
			case token.KindRParen:
				if n := len(stack); n > 0 {
					p.opens[k] = stack[n-1]
					stack = stack[:n-1]
				}
			}
		}
	}
	if j < 0 || j >= len(p.opens) || p.toks[j].Kind != token.KindRParen {
		return -1
	}
	return int(p.opens[j])
}

// continueAfterStatement is called by skipProceduralConstruct once a
// statement or block at depth zero has just completed. It first consumes
// a do-while's trailing "while (cond);" clause if present (the true
// terminator of the whole do-while -- not a new statement of its own, so
// this always happens regardless of the return value below), then
// reports whether the caller should keep scanning rather than return:
// true iff an immediately following "else" is present (an if/else
// chain's next branch, consumed here so the chain's remaining branch is
// skipped as part of the same construct -- looping naturally handles an
// "else if ... else ..." chain of any length, since each "else"/"if" this
// consumes just leaves the next branch to be discovered the same way).
// A bare "while (cond);" with no following "else" means the whole
// construct is fully consumed, so it must NOT itself signal "keep
// scanning" -- doing so would resume the generic per-token loop with
// nothing left to bound it, consuming whatever unrelated declaration
// follows.
func (p *parser) continueAfterStatement() bool {
	if p.peek().Kind == token.KindKeyword && p.peek().Text == "while" {
		p.advance() // "while"
		p.skipParenGroup()
		if p.peek().Kind == token.KindSemi {
			p.advance()
		}
	}
	if p.peek().Kind == token.KindKeyword && p.peek().Text == "else" {
		p.advance() // "else"
		return true
	}
	return false
}

// hasEndsequence reports whether the randsequence at the cursor is closed
// before the end of whatever holds it. One that is not, as while it is being
// typed, is skipped like any statement, so that it takes no more with it.
func (p *parser) hasEndsequence() bool {
	for i := 1; ; i++ {
		switch t := p.peekAt(i); {
		case t.Kind == token.KindEOF:
			return false
		case t.Kind == token.KindKeyword && t.Text == "endsequence":
			return true
		case t.Kind == token.KindKeyword && (t.Text == "randsequence" || isEndKeyword(t.Text) || outsideBrackets[t.Text]):
			return false
		}
	}
}

// checkChaining reports a call of the base class's constructor that is not the
// first statement of this one (LRM 8.15).
func (p *parser) checkChaining(stmts []ast.Stmt) {
	for _, s := range stmts[min(1, len(stmts)):] {
		x, ok := s.(*ast.ExprStmt)
		if !ok {
			continue
		}
		e := x.X
		if c, ok := e.(*ast.Call); ok {
			e = c.Func
		}
		if m, ok := e.(*ast.MemberSelect); ok && m.Member == "new" {
			if _, ok := m.X.(*ast.Super); ok {
				pos := s.Pos()
				p.errs = append(p.errs, Error{Clause: "8.17", File: pos.File, Line: pos.Line, Character: pos.Character, Message: "super.new must be the first statement of a constructor"})
			}
		}
	}
}

// unnamedPrototypeType reads a built-in data type that is the whole of the
// rest of an argument, the form of a prototype argument with no name (LRM
// Annex A.2.7 footnote 28). It moves nothing and reports false otherwise.
func (p *parser) unnamedPrototypeType() (ast.Type, bool) {
	if tok := p.peek(); tok.Kind != token.KindKeyword || !(dataTypeKeywords[tok.Text] || tok.Text == "var") {
		return ast.Type{}, false
	}
	save, saveErrs := p.pos, len(p.errs)
	if p.peek().Text == "var" {
		p.advance()
	}
	t := p.parseDataType()
	if p.pos == len(p.toks) && len(p.errs) == saveErrs {
		return t, true
	}
	p.pos, p.errs = save, p.errs[:saveErrs]
	return ast.Type{}, false
}
