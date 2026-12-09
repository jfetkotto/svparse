package preprocessor

import (
	"sync"

	"github.com/jfetkotto/svparse/v2/lexer"
)

// LexCache holds the lexed form of included files, by path, for the calls of
// one design. A file counts as the same while its text is.
type LexCache struct{ files sync.Map } // path -> *lexedFile

type lexedFile struct {
	text     string
	toks     []Token
	comments []Comment
	errs     []lexer.Error
}

// lexInclude is lexToTokens for an included file, from the cache when it has
// the file as it is now.
func (p *preprocessor) lexInclude(file, text string) []Token {
	if p.lexed == nil {
		return p.lexToTokens(file, text)
	}
	if v, ok := p.lexed.files.Load(file); ok {
		if f := v.(*lexedFile); f.text == text {
			if p.keepComments {
				p.comments = append(p.comments, f.comments...)
			}
			for _, e := range f.errs {
				p.errorf(file, e.Line, e.Character, "%s", e.Message)
			}
			return f.toks
		}
	}
	// Lex into a scratch preprocessor's fields, to keep what it reports.
	before, nc := len(p.errs), len(p.comments)
	toks := p.lexToTokens(file, text)
	f := &lexedFile{text: text, toks: toks}
	f.comments = append(f.comments, p.comments[nc:]...)
	for _, e := range p.errs[before:] {
		f.errs = append(f.errs, lexer.Error{Line: e.Line, Character: e.Character, Message: e.Message})
	}
	p.lexed.files.Store(file, f)
	return toks
}
