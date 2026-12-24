// Package preprocessor implements SV compiler-directive handling on top
// of svparse/lexer's token stream: macro definition and expansion,
// conditional compilation, and “ `include “ resolution, all with
// source maps so an expanded or included token still resolves back to a
// real, editor-true position rather than "somewhere inside a macro
// definition" or "the position “ `include “ itself sat at". Like the
// lexer, it's error-tolerant: malformed directives are recorded and
// skipped, never fatal.
//
// This package is purely syntactic, same as the rest of svparse: it has
// no notion of a workspace, multiple files beyond what “ `include “
// itself pulls in, or which macros "should" already be defined coming
// in. A caller wanting company-workspace-wide `+define+`/`+incdir+`
// semantics (as sigils's filelist convention allows) builds that on top,
// via IncludeResolver and whatever it seeds into a fresh call to
// Preprocess.
package preprocessor

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/token"
)

// Token is one preprocessed token. Kind/Text/Line/Character (embedded
// from token.Token) always describe its true position in File -- they
// are never rewritten by expansion. MacroName/InvokedFrom are set iff
// this token is the result of expanding a macro, letting a caller walk
// back to the real invocation site (or, if that invocation was itself
// inside another expansion, further back still) instead of stopping at
// "somewhere inside a macro definition".
//
// The embedded token.Token's Text is a slice of the source text it was lexed
// from (the file, an included file, or a macro's defining file), not a copy,
// so a kept Text keeps that whole source alive. A caller that keeps one
// long-term should strings.Clone it.
type Token struct {
	token.Token
	File        string
	MacroName   string
	InvokedFrom *Token
	// Nettype is, on the keyword that opens a module, interface or program,
	// the `default_nettype in force there (LRM 22.8).
	Nettype Nettype
	// Drive is, on the same keywords, the `unconnected_drive in force there
	// (LRM 22.9).
	Drive Drive
	// Demoted is set on a word that is a keyword of the language but not of
	// the `begin_keywords set in force, so it is an ordinary identifier there
	// (LRM 22.14).
	Demoted bool
	// Joined is set if a macro made the token of more than one piece, with a
	// paste or at the edge of a macro use (LRM 22.5.1). Its position is where
	// the first piece is written, and the source has another text there: with
	// "`define F(a) a``_n", `F(foo) gives foo_n, placed at foo.
	Joined bool
	// layout says, only while a macro is being expanded, how the text of the
	// expansion lays the token out. No token of the output has one.
	layout layout
}

// Error is a non-fatal problem noticed while preprocessing (a malformed
// directive, an unbalanced “ `ifdef“/“ `endif“, ...). Preprocess never
// stops or panics because of one.
type Error struct {
	File      string
	Line      int
	Character int
	Message   string
	// Clause is the IEEE 1800-2023 clause that states the rule, "" for none.
	Clause string
}

// IncludeResolver resolves an “ `include “d path (as written in source)
// against the file that referenced it, returning the included file's
// text and a canonical path used both for source-map attribution and
// include-cycle detection. Preprocess never touches a filesystem
// directly -- this is the only seam a workspace-specific caller
// implements, mirroring how sigils's own workspace.FilelistDiscoverer
// already resolves and dedupes paths in its own domain.
type IncludeResolver interface {
	Resolve(includedPath, fromFile string) (text, resolvedPath string, err error)
}

// tokenSource is one entry in the preprocessor's expansion stack: a
// flat, already position-tagged token slice plus a cursor. A lexed file,
// an expanded macro invocation, and an “ `include “d file's tokens are
// all represented this way, so one iterative main loop handles any of
// them uniformly instead of recursing.
type tokenSource struct {
	toks  []Token
	pos   int
	onPop func() // e.g. clearing include-cycle or macro-self-reference tracking
	// file is the cached lexing toks come from, for an included file read
	// from a LexCache; nil otherwise.
	file *lexedFile
	// charged is set on a macro expansion, whose tokens were charged to the
	// step budget as they were built, so reading them is not charged again.
	charged bool
	// gapAfter is set on an expansion with white space after its last token.
	gapAfter bool
	// inName is set on the expansion of a use within an escaped identifier.
	inName bool
}

type preprocessor struct {
	keepComments bool
	comments     []Comment // see Options.KeepComments
	lexed        *LexCache

	stack  []*tokenSource
	macros *macroTable
	// references collects the names looked up, when it is wanted.
	references map[string]bool
	// written collects the names defined or undefined, along with references;
	// cleared is set by `undefineall.
	written     map[string]bool
	cleared     bool
	expanding   map[string]bool
	including   map[string]bool // resolved paths currently on the active include stack -- see handleInclude
	cond        []condFrame
	resolver    IncludeResolver
	nettype     Nettype             // the last `default_nettype, for emit
	drive       Drive               // the `unconnected_drive in force, for emit
	designDepth int                 // open module/interface/... declarations, for `resetall
	depthBefore int                 // designDepth before the last keyword put
	condDepth   int                 // parentheses open in a conditional expression
	keywords    []func(string) bool // open `begin_keywords regions; nil = every keyword is reserved

	// out is the output so far: done holds the chunks already filled, in
	// order, and out the one being filled (see put).
	out  []Token
	done [][]Token
	errs []Error

	// steps counts the work done: each token read from a file or include,
	// and each token a macro expansion builds. maxSteps bounds it -- see
	// maxPreprocessSteps.
	steps    int
	maxSteps int

	// seam is set from the start of a macro use, and from the end of its
	// expansion, to the next token put: that token may be one with the token
	// put last. abut is, then, whether nothing was written between the last
	// one and what is read now (see joinLast).
	seam, abut bool
	// plainUse is, at a seam, the use written in the source itself, not in a
	// macro, with no white space before it, whose start is the seam. split is
	// 1 + the index of the error for the token put last being split at such an
	// edge, or 0. joining, if not nil, holds the text of the token put last,
	// that joins made (see grow).
	plainUse *Token
	split    int
	joining  *strings.Builder

	// unclosed holds, for a source on the stack in which a macro argument
	// or parameter list was found unclosed, whether a list started at each
	// position of it would be too (see splitBalancedArgs). Kept here, not on
	// tokenSource, which every expansion allocates.
	unclosed map[*tokenSource][]bool

	// copyAlways turns off passThrough, so a test can hold the two ways a
	// file can go to each other.
	copyAlways bool
}

// maxPreprocessSteps bounds the total work one Preprocess call may do, in
// steps: a token read from a file or an include, or a token built by a macro
// expansion (which is then read without a further step).
//
// The expanding/including guards stop a macro or include that references
// ITSELF, but nothing stops non-recursive exponential growth: "`define A
// `B `B", "`define B `C `C", thirty levels deep, expands to 2^30 tokens
// with no cycle anywhere, and one macro using its formal n times with an
// n-token actual builds n*n tokens. This library promises never to panic or stop on
// malformed source, and without a budget it keeps that promise the wrong
// way -- it doesn't panic, it just never returns, and a language server
// indexing a whole workspace loses a worker and its memory to one file.
//
// The limit is deliberately far above any real input: a 10k-line
// SystemVerilog file is on the order of 100k tokens, so 100k steps, and even
// a deep include tree stays orders of magnitude under this.
const maxPreprocessSteps = 20_000_000

// Preprocess preprocesses text (path's contents, already read by the
// caller -- e.g. an open editor buffer or a disk read, same "open buffer
// wins" pattern a caller likely already applies before calling this) and
// every file it transitively includes via resolver.
//
// Token and comment texts are slices of text and of each included file's
// text, not copies (see Token): a string kept from the result keeps the
// source it came from alive.
func Preprocess(path, text string, resolver IncludeResolver) ([]Token, []Error) {
	return PreprocessWithOptions(path, text, resolver, Options{})
}

// Options carries preprocessing configuration beyond the always-required
// path/text/resolver, kept separate so adding a new option never breaks
// Preprocess's existing callers.
type Options struct {
	// InitialMacros seeds object-like macros as if each had been
	// `` `define ``d before the first token of path -- the preprocessing
	// equivalent of a compiler's "-D" / "+define+" command-line flags. A
	// map value of "" defines the name with an empty body (`` `define FOO ``,
	// no replacement text); a non-empty value is lexed into the macro's
	// body tokens (`` `define FOO <value> ``). There is no way to seed a
	// function-like macro this way, matching +define+'s own CLI-level
	// semantics -- it only ever defines a name to a flat token sequence.
	InitialMacros map[string]string

	// Macros are definitions in force before the file's first token: the
	// Result.Macros of the file before it, when the files make one
	// compilation unit and directives carry from one to the next (LRM
	// 3.12.1). nil starts a unit: empty, then InitialMacros, which are not
	// applied again to a file that continues one.
	Macros *Macros

	// KeepComments makes PreprocessDetailed return the comments of the file and
	// of everything it includes. It has no effect on PreprocessWithOptions,
	// which has nowhere to return them, and it never changes the tokens.
	KeepComments bool

	// Lexed, if set, keeps what lexing each included file gave, so that a file
	// read by many of the files of a design is lexed once. It may be shared
	// by concurrent calls. The tokens are shared and never written.
	Lexed *LexCache

	// RecordReferences makes PreprocessDetailed return Result.References,
	// Result.Written and Result.Cleared.
	RecordReferences bool
}

// Comment is a source comment with the file it is in. Its position is its true
// position in File, like a Token's.
type Comment struct {
	token.Comment
	File string
}

// Result is everything a preprocessing run produces.
type Result struct {
	Tokens   []Token
	Errors   []Error
	Comments []Comment // only with Options.KeepComments, in the order the sources were read
	// Macros are the definitions in force at the end of the file, to hand to
	// the next file of the same compilation unit (Options.Macros). It is
	// Options.Macros itself when the file changed nothing.
	Macros *Macros
	// References are, in order and only with Options.RecordReferences, the
	// names whose definitions the result depended on, defined or not: macros
	// used, tested by `ifdef and the like, or undefined, and "`default_nettype"
	// if a design element took its setting from the starting set. A change to the
	// starting set that touches none of them changes nothing but Macros.
	References []string
	// Written are, likewise, the names the file defined or undefined, whether
	// or not that changed them, and "`default_nettype" if it set that. With References it says what another starting
	// set would do: a file that refers to none of the differences leaves that
	// set Updated, from Macros, with these.
	Written []string
	// Cleared is set, likewise, if the file removed every definition
	// (`undefineall), whatever it started from.
	Cleared bool
}

// Macros is a set of macro definitions carried from one file to the next,
// along with the `default_nettype and `unconnected_drive in force, which
// carry as they do. It
// is immutable, so one value may start several files, at once if need be, and
// sets made one from another share what they have in common.
type Macros struct {
	root    *macroTable
	nettype Nettype
	drive   Drive
}

// PreprocessDetailed is PreprocessWithOptions that returns a Result, so it can
// also hand back the comments (see Options.KeepComments). The tokens and errors
// are exactly what PreprocessWithOptions returns.
//
// Comments come from every source text read: the file, and each `include in
// the order it was reached. A comment inside an inactive `ifdef branch is
// still returned, since it is still in the file; one inside a `define body is
// returned once, where it is written, not once per expansion. A file that is
// included twice has its comments returned twice; see CommentIndex.
//
// Token, comment and macro texts share the source they were lexed from, as
// Preprocess's do: strings.Clone any one that is kept long-term.
func PreprocessDetailed(path, text string, resolver IncludeResolver, opts Options) Result {
	return newPreprocessor(resolver).preprocess(path, text, opts)
}

func (p *preprocessor) preprocess(path, text string, opts Options) Result {
	p.keepComments = opts.KeepComments
	p.lexed = opts.Lexed
	if opts.RecordReferences {
		p.references, p.written = map[string]bool{}, map[string]bool{}
	}
	if opts.Macros != nil {
		p.macros, p.nettype, p.drive = opts.Macros.root, opts.Macros.nettype, opts.Macros.drive
	} else {
		p.seedInitialMacros(opts.InitialMacros)
	}
	p.including[path] = true
	p.pushFile(path, text)
	if p.copyAlways || !p.passThrough() {
		p.out = make([]Token, 0, len(p.stack[0].toks)) // most of what comes out
		p.run()
	}
	p.endJoin()
	p.reportUnterminatedConditionals()
	macros := opts.Macros
	if macros == nil || macros.root != p.macros || macros.nettype != p.nettype || macros.drive != p.drive {
		macros = &Macros{root: p.macros, nettype: p.nettype, drive: p.drive}
	}
	return Result{Tokens: p.output(), Errors: p.errs, Comments: p.comments, Macros: macros,
		References: slices.Sorted(maps.Keys(p.references)),
		Written:    slices.Sorted(maps.Keys(p.written)),
		Cleared:    p.references != nil && p.cleared}
}

// PreprocessWithOptions is Preprocess with additional configuration -- see
// Options. Its texts share the source as Preprocess's do.
func PreprocessWithOptions(path, text string, resolver IncludeResolver, opts Options) ([]Token, []Error) {
	// Comments have nowhere to go here, so don't spend time collecting them.
	opts.KeepComments = false
	r := PreprocessDetailed(path, text, resolver, opts)
	return r.Tokens, r.Errors
}

// passThrough handles a file with no backtick token in it: no directive, no
// macro use, no token paste and no stringizing quote (LRM 22). Every token
// but the end marker comes out as it went in, settled as emit would, so the
// file's own slice becomes the output in place, without copying each token
// into a second one. It reports false, having done nothing, for any other file, and
// for one longer than the step budget, which run reports.
func (p *preprocessor) passThrough() bool {
	toks := p.stack[0].toks
	if len(toks) > p.maxSteps {
		return false
	}
	for i := range toks {
		switch toks[i].Kind {
		case token.KindDirective, token.KindPaste, token.KindMacroQuote, token.KindMacroEscQuote:
			return false
		}
	}
	n := len(toks)
	if n > 0 && toks[n-1].Kind == token.KindEOF {
		n-- // lexer.Lex ends every file with one, which run drops
	}
	for i := range toks[:n] {
		p.settle(&toks[i])
	}
	// The design element depth that emit tracks matters only to `resetall,
	// a directive, so it is not kept here.
	p.out = toks[:n:n]
	p.stack, p.steps = nil, len(toks)
	return true
}

// newPreprocessor builds a preprocessor with the default step budget.
// Separate from PreprocessWithOptions so a test can lower maxSteps
// without having to drive a 20-million-token expansion to prove the
// budget works.
func newPreprocessor(resolver IncludeResolver) *preprocessor {
	return &preprocessor{
		expanding: make(map[string]bool),
		including: make(map[string]bool),
		resolver:  resolver,
		maxSteps:  maxPreprocessSteps,
	}
}

// initialMacroFile tags the defFile/File of anything seeded via
// Options.InitialMacros, distinguishing it from a real source position in
// error messages and source-map attribution.
const initialMacroFile = "<command-line>"

func (p *preprocessor) seedInitialMacros(macros map[string]string) {
	for name, value := range macros {
		body := p.lexToTokens(initialMacroFile, value)
		// lexToTokens (like lexer.Lex) always appends a trailing KindEOF
		// sentinel -- fine for a tokenSource (run's main loop skips
		// KindEOF explicitly), but macroDef.body is consumed directly by
		// substitute with no such filter, so it must not carry one here
		// the way a `` `define ``-parsed body (built by collectLogicalLine,
		// which stops before EOF) never does.
		if n := len(body); n > 0 && body[n-1].Kind == token.KindEOF {
			body = body[:n-1]
		}
		p.macros = p.macros.set(name, &macroDef{
			name:    name,
			body:    body,
			defFile: initialMacroFile,
		})
	}
}

// lexToTokens lexes text (from file) into preprocessor Tokens, all
// tagged with File and no macro attribution -- shared by the root push
// and “ `include “, the only two places raw text becomes a token
// source (a macro expansion's source is built by substitution instead,
// see expandMacro).
func (p *preprocessor) lexToTokens(file, text string) []Token {
	var lexToks []token.Token
	var lexErrs []lexer.Error
	if p.keepComments && file != initialMacroFile {
		var comments []token.Comment
		lexToks, comments, lexErrs = lexer.LexWithComments(text)
		for _, c := range comments {
			p.comments = append(p.comments, Comment{Comment: c, File: file})
		}
	} else {
		lexToks, lexErrs = lexer.Lex(text)
	}
	for _, e := range lexErrs {
		p.errorf(file, e.Line, e.Character, e.Clause, "%s", e.Message)
	}
	toks := make([]Token, len(lexToks))
	for i, t := range lexToks {
		toks[i] = Token{Token: t, File: file}
	}
	return toks
}

func (p *preprocessor) pushFile(path, text string) {
	p.stack = append(p.stack, &tokenSource{toks: p.lexToTokens(path, text)})
}

// charge counts n steps of work against maxSteps, and reports false, having
// reported that the budget is spent, if that goes over it. The caller then
// stops preprocessing (p.stack = nil): what is left of the input is not read.
// The error is at the use written in the source that tok came from
// (outermostUse), not inside a define body.
func (p *preprocessor) charge(n int, tok Token) bool {
	p.steps += n
	if p.steps <= p.maxSteps {
		return true
	}
	at := outermostUse(tok)
	// A limit of this tool, which no clause of the standard speaks of.
	p.errorf(at.File, at.Line, at.Character,
		"", "preprocessing exceeded %d steps; giving up (runaway macro expansion?)", p.maxSteps)
	return false
}

func (p *preprocessor) run() {
	for len(p.stack) > 0 {
		src := p.stack[len(p.stack)-1]
		if src.pos >= len(src.toks) {
			p.stack = p.stack[:len(p.stack)-1]
			if src.onPop != nil {
				src.onPop()
			}
			if src.charged {
				p.endUse(src)
			}
			if p.unclosed != nil {
				delete(p.unclosed, src) // nothing reads a popped source
			}
			continue
		}
		if !src.charged && !p.charge(1, src.toks[src.pos]) {
			p.stack = nil
			return
		}

		tok := src.toks[src.pos]
		src.pos++

		switch {
		case tok.Kind == token.KindEOF:
			// Each source's own EOF sentinel is just a boundary marker
			// (lexer.Lex always appends one) -- never emitted.
		case tok.Kind == token.KindDirective:
			p.handleDirective(tok, src)
		case tok.Kind == token.KindPaste || tok.Kind == token.KindMacroQuote || tok.Kind == token.KindMacroEscQuote:
			// A “ `` “/“ `" “ reaching the main loop directly (rather than
			// via expandMacro pushing a macroDef.body -- see substitute,
			// which always resolves these away before the result is
			// pushed) means one appeared outside any `define body, where
			// it's meaningless. Dropped like any other token would be
			// inside an inactive `ifdef branch (no error there, same as
			// everywhere else); recorded as an error when active, rather
			// than silently passed through to a parser that has never
			// heard of either kind.
			if p.active() {
				p.errorf(tok.File, tok.Line, tok.Character, "22.5.1", "%q is only meaningful inside a `define body", tok.Text)
			}
		case p.active():
			if p.seam {
				if p.joinLast(tok, src, gapAt(src, src.pos-1)) {
					continue
				}
				p.seam = false
			}
			if inNameOnly(&tok) {
				if tok = afterName(tok); tok.Kind == token.KindDirective {
					p.handleDirective(tok, src)
					continue
				}
			}
			p.emit(tok)
		}
	}
}

// knownArgumentDirectives are compiler directives (LRM chapter 22) this
// preprocessor recognizes by name and removes from the output: their
// arguments are validated by checkDirective, and `default_nettype is tracked
// (trackNettype), but none of them reaches the parser as tokens. Recognizing
// them by name (rather than treating them
// like any other backtick-prefixed token) is what lets handleDirective
// safely discard the rest of their line: an unrecognized backtick-
// prefixed token might just be an inline reference to an undefined macro
// (e.g. “ `WIDTH “ inside "logic [`WIDTH-1:0] data;"), which must NOT
// have the rest of its line eaten, so only directives named here get that
// treatment.
var knownArgumentDirectives = map[string]bool{
	"timescale":           true,
	"default_nettype":     true,
	"unconnected_drive":   true,
	"nounconnected_drive": true,
	"pragma":              true,
	"line":                true,
	"celldefine":          true,
	"endcelldefine":       true,
	"resetall":            true,
	// The optional directives of Annex E, read and dropped: they steer a
	// simulator's delay and charge-decay models, which nothing here uses.
	"default_decay_time":      true,
	"default_trireg_strength": true,
	"delay_mode_distributed":  true,
	"delay_mode_path":         true,
	"delay_mode_unit":         true,
	"delay_mode_zero":         true,
}

// bareDirectives are the ones of those that take no argument (LRM 22.3, 22.10,
// E.5).
var bareDirectives = map[string]bool{
	"resetall": true, "celldefine": true, "endcelldefine": true,
	"delay_mode_distributed": true, "delay_mode_path": true, "delay_mode_unit": true, "delay_mode_zero": true,
}

// handleDirective dispatches a KindDirective token by name. Every SV
// macro invocation is ALSO a KindDirective token at the lexical level
// (“ `WIDTH“, “ `FOO(a,b)“ -- a macro reference is backtick-prefixed,
// lexically indistinguishable from a real directive until its name is
// looked up), which is why macro expansion lives in this dispatch's
// fallback case rather than being triggered by KindIdent tokens.
func (p *preprocessor) handleDirective(tok Token, src *tokenSource) {
	switch tok.Text {
	case "ifdef":
		p.handleIfdef(tok, src, false)
	case "ifndef":
		p.handleIfdef(tok, src, true)
	case "elsif":
		p.handleElsif(tok, src)
	case "else":
		p.handleElse(tok)
	case "endif":
		p.handleEndif(tok)
	default:
		if !p.active() {
			return // define/undef/macro-expansion are all skipped inside a false `ifdef branch; conditional-control directives above are the only ones always processed, to keep `ifdef/`endif nesting balanced through the skip.
		}
		switch tok.Text {
		case "define":
			p.handleDefine(tok, src)
		case "undef":
			p.handleUndef(tok, src)
		case "undefineall":
			p.macros, p.cleared = nil, true
		case "include":
			p.handleInclude(tok, src)
		case "begin_keywords":
			p.handleBeginKeywords(tok, src)
		case "end_keywords":
			p.handleEndKeywords(tok)
		case "__FILE__":
			// LRM 22.13: the name of the file being compiled, as a string.
			t := tok
			t.Kind, t.Text = token.KindStringLiteral, `"`+tok.File+`"`
			if !partOfName(tok, src) || !p.joinName(t, p.startUse(src, src.pos-1)) {
				p.emit(t)
			}
		case "__LINE__":
			// LRM 22.13: the line number, counted from 1.
			t := tok
			t.Kind, t.Text = token.KindIntLiteral, strconv.Itoa(tok.Line+1)
			if gap := p.startUse(src, src.pos-1); !p.joinLast(t, src, gap) {
				p.emit(t)
				p.abut = true
			}
			p.plainUse = nil
		default:
			if def, ok := p.lookup(tok.Text); ok {
				if !withinOwnExpansion(tok) {
					p.expandMacro(def, tok, src)
					return
				}
				// A macro whose expansion contains a use of itself is an
				// error (LRM 22.5.1), reported at the use written in the
				// source. The inner use passes through as a token, as an
				// undefined macro's does.
				root := outermostUse(tok)
				p.errorf(root.File, root.Line, root.Character, "22.5.1", "macro `%s expands to a use of itself", tok.Text)
				p.putUse(tok, src)
				return
			}
			if knownArgumentDirectives[tok.Text] {
				// A recognized directive whose arguments checkDirective
				// validates and which produces no output, so its name and argument
				// tokens (the rest of this logical line, possibly empty --
				// e.g. `resetall`/`celldefine` take none) still shouldn't
				// leak into the output stream, where a parser has no way to
				// make sense of them ("wire" left dangling after
				// `default_nettype wire`). Consistent with every
				// conditional/macro-handled directive above, none of which
				// produce output tokens of their own either.
				var args []Token
				// What follows one that takes no argument is ordinary source,
				// and reported there if it makes no sense.
				if !bareDirectives[tok.Text] {
					args = p.collectLogicalLine(tok, src, tok.Line).toks
				}
				p.checkDirective(tok, args)
				p.trackNettype(tok, args)
				p.trackDrive(tok, args)
				p.skipProtectedText(tok, args, src)
				return
			}
			if v, ok := coverageConstants[tok.Text]; ok {
				// LRM 20.14 predefines these; emitted at the reference's own
				// position, as a literal, so the tokens sit inside whatever
				// expression holds them. A macro of the same name wins (above).
				if v < 0 {
					minus := tok
					minus.Kind, minus.Text = token.KindSub, "-"
					p.emit(minus)
					v = -v
				}
				num := tok
				num.Kind, num.Text = token.KindIntLiteral, strconv.Itoa(v)
				p.emit(num)
				return
			}
			// A truly unrecognized directive, or a bare reference to an
			// undefined/currently-self-expanding macro (indistinguishable
			// from each other lexically -- both are just a backtick-
			// prefixed identifier): pass through as a single token rather
			// than erroring or consuming the rest of the line, since this
			// might just be an inline macro reference inside a larger
			// expression ("logic [`WIDTH-1:0] data;" with WIDTH never
			// `defined), not a line-level directive.
			p.putUse(tok, src)
		}
	}
}

// skipProtectedText drops the encrypted text that follows a "`pragma protect
// data_block" (or key_block, digest_block) line, up to the next directive: it
// is base64 or similar text, not SystemVerilog, and its characters would
// otherwise reach the parser as tokens (LRM 34.4, 34.5).
func (p *preprocessor) skipProtectedText(tok Token, args []Token, src *tokenSource) {
	if tok.Text != "pragma" || len(args) < 2 || args[0].Text != "protect" {
		return
	}
	switch args[1].Text {
	case "data_block", "key_block", "digest_block":
	default:
		return
	}
	for src.pos < len(src.toks) {
		t := src.toks[src.pos]
		if t.Kind == token.KindEOF || t.Kind == token.KindDirective {
			return
		}
		src.pos++
	}
}

// next returns the next token from src, or ok=false if src is exhausted
// (including hitting its own EOF sentinel). Directive-argument parsing
// (a macro name, a body, ...) never crosses into a different source on
// the stack -- a directive that runs off the end of its own file is
// simply malformed, and its argument list ends there.
func (p *preprocessor) next(src *tokenSource) (tok Token, ok bool) {
	if src.pos >= len(src.toks) || src.toks[src.pos].Kind == token.KindEOF {
		return Token{}, false
	}
	tok = src.toks[src.pos]
	src.pos++
	return tok, true
}

// peek returns the next token from src without consuming it, or
// ok=false on the same terms as next.
func (p *preprocessor) peek(src *tokenSource) (tok Token, ok bool) {
	if src.pos >= len(src.toks) || src.toks[src.pos].Kind == token.KindEOF {
		return Token{}, false
	}
	return src.toks[src.pos], true
}

func (p *preprocessor) errorf(file string, line, char int, clause, format string, args ...any) {
	p.errs = append(p.errs, Error{Clause: clause, File: file, Line: line, Character: char, Message: fmt.Sprintf(format, args...)})
}

// coverageConstants are the constants of the coverage control system functions
// (LRM 20.14, "Coverage system functions").
var coverageConstants = map[string]int{
	"SV_COV_START": 0, "SV_COV_STOP": 1, "SV_COV_RESET": 2, "SV_COV_CHECK": 3,
	"SV_COV_MODULE": 10, "SV_COV_HIER": 11,
	"SV_COV_ASSERTION": 20, "SV_COV_FSM_STATE": 21, "SV_COV_STATEMENT": 22, "SV_COV_TOGGLE": 23,
	"SV_COV_ERROR": -2, "SV_COV_NOCOV": -1, "SV_COV_OK": 0, "SV_COV_PARTIAL": 2,
}

// withinOwnExpansion reports whether a macro use came from the body of the
// macro it names, directly or through the macros that body used: expanding
// it again would never end. A use written in an argument keeps the origin of
// where the argument was written, so "`MAX(a, `MAX(b, c))" expands both.
func withinOwnExpansion(tok Token) bool {
	for t, i := &tok, 0; t != nil && i < maxMacroChain; t, i = t.InvokedFrom, i+1 {
		if t.MacroName == tok.Text {
			return true
		}
	}
	return false
}

// outermostUse is the macro use written in the source that tok's expansion
// started from: the end of its chain of invocations.
func outermostUse(tok Token) Token {
	t := tok
	for i := 0; t.InvokedFrom != nil && i < maxMacroChain; i++ {
		t = *t.InvokedFrom
	}
	return t
}

// maxMacroChain bounds the walk up a token's chain of invocations.
const maxMacroChain = 10000

// lookup is the definition of name in force, noting that it was asked for.
func (p *preprocessor) lookup(name string) (*macroDef, bool) {
	if p.references != nil {
		p.references[name] = true
	}
	return p.macros.get(name)
}

// note records that name was defined or undefined.
func (p *preprocessor) note(name string) {
	if p.written != nil {
		p.written[name] = true
	}
}
