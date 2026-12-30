package preprocessor

import (
	"sync"

	"github.com/jfetkotto/svparse/v2/lexer"
)

// LexCache holds the lexed form of included files, by path, for the calls of
// one design. A request for comments re-lexes an unchanged file if the
// previous call skipped comment collection.
type LexCache struct{ files sync.Map } // path -> *lexedFile

type lexedFile struct {
	text     string
	toks     []Token
	comments []Comment
	errs     []lexer.Error

	// A nil comments slice can also mean the file has no comments.
	commentsCollected bool

	// bodies is the body of each define in toks that spans lines, by the
	// index its body starts at: the same header's defines are read again
	// for every file that includes it, and the body of one with
	// continuations is a copy (see collectLogicalLine). Shared by the
	// goroutines preprocessing with the cache; a body is never changed.
	bodies sync.Map // int -> logicalLine
}

// logicalLine is a define body collected from a file, and the index after it.
type logicalLine struct {
	toks []Token
	end  int
	// opens and closes are a continued new line before the first token and
	// after the last: the text of a macro holds them too (LRM 22.5.1).
	opens, closes bool
}

// lexInclude is lexToTokens for an included file, from the cache when it has
// the file as it is now; f is the cache's entry, if there is one.
func (p *preprocessor) lexInclude(file, text string) (toks []Token, f *lexedFile) {
	if p.lexed == nil {
		return p.lexToTokens(file, text), nil
	}
	if v, ok := p.lexed.files.Load(file); ok {
		if f := v.(*lexedFile); f.text == text && (!p.keepComments || f.commentsCollected) {
			if p.keepComments {
				p.comments = append(p.comments, f.comments...)
			}
			for _, e := range f.errs {
				p.errorf(file, e.Line, e.Character, e.Clause, "%s", e.Message)
			}
			return f.toks, f
		}
	}
	// Build a new entry since other callers may still be reading the old one.
	before, nc := len(p.errs), len(p.comments)
	toks = p.lexToTokens(file, text)
	f = &lexedFile{text: text, toks: toks, commentsCollected: p.keepComments}
	f.comments = append(f.comments, p.comments[nc:]...)
	for _, e := range p.errs[before:] {
		f.errs = append(f.errs, lexer.Error{Line: e.Line, Character: e.Character, Message: e.Message, Clause: e.Clause})
	}
	p.lexed.files.Store(file, f)
	return toks, f
}
