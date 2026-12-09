package parser

import (
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// Checks of constructs whose text the tree keeps or drops unread. They only
// report: what is made of the text does not change, so a half-typed line gives
// the same tree it did.

// shape steps through the tokens of one item.
type shape struct {
	toks []preprocessor.Token
	i    int
}

func (s *shape) done() bool { return s.i >= len(s.toks) }

func (s *shape) kind(k token.Kind) bool {
	if s.done() || s.toks[s.i].Kind != k {
		return false
	}
	s.i++
	return true
}

func (s *shape) word(text string) bool {
	if s.done() || s.toks[s.i].Text != text {
		return false
	}
	s.i++
	return true
}

// dotted takes "a" or "a.b.c", at most parts names of it.
func (s *shape) dotted(parts int) (n int, ok bool) {
	for {
		if !s.kind(token.KindIdent) {
			return n, false
		}
		if n++; n == parts || !s.kind(token.KindDot) {
			return n, true
		}
	}
}

// exportItem reports whether part is "pkg::name" or "pkg::*" (LRM 26.6).
func exportItem(part []preprocessor.Token) bool {
	s := &shape{toks: part}
	return s.kind(token.KindIdent) && s.kind(token.KindColonColon) &&
		(s.kind(token.KindMul) || s.kind(token.KindIdent)) && s.done()
}

// exportAll reports whether parts are "*::*" alone.
func exportAll(parts [][]preprocessor.Token) bool {
	if len(parts) != 1 {
		return false
	}
	s := &shape{toks: parts[0]}
	return s.kind(token.KindMul) && s.kind(token.KindColonColon) && s.kind(token.KindMul) && s.done()
}

// dpiExport reports whether toks are "[c_name =] function|task name" (LRM
// 35.7).
func dpiExport(toks []preprocessor.Token) bool {
	s := &shape{toks: toks}
	if len(toks) > 1 && toks[1].Kind == token.KindAssign {
		if !s.kind(token.KindIdent) {
			return false
		}
		s.i++
	}
	return (s.word("function") || s.word("task")) && s.kind(token.KindIdent) && s.done()
}

// configRule reports whether toks are what may follow the keyword kind of a
// configuration rule (LRM 33.4.1).
func configRule(kind string, toks []preprocessor.Token) bool {
	s := &shape{toks: toks}
	library := false
	switch kind {
	case "default":
	case "instance":
		if _, ok := s.dotted(len(toks)); !ok {
			return false
		}
	case "cell":
		n, ok := s.dotted(2)
		if !ok {
			return false
		}
		library = n == 2
	}
	switch {
	case s.word("liblist"):
		for s.kind(token.KindIdent) {
		}
		// A cell already named in a library takes no list of them.
		return s.done() && !library
	case kind != "default" && s.word("use"):
		named := false
		if !s.done() && s.toks[s.i].Kind == token.KindIdent {
			if _, ok := s.dotted(2); !ok {
				return false
			}
			named = true
		}
		// Parameter assignments, ".W(8)" or "#(...)".
		if !s.done() && (s.toks[s.i].Kind == token.KindDot || s.toks[s.i].Kind == token.KindHash) {
			for !s.done() && s.toks[s.i].Kind != token.KindColon {
				s.i++
			}
			named = true
		}
		if s.kind(token.KindColon) && !s.word("config") {
			return false
		}
		return named && s.done()
	}
	return false
}

// designList reports whether toks are "{[library.]cell}" (LRM 33.4.1.1).
func designList(toks []preprocessor.Token) bool {
	s := &shape{toks: toks}
	for !s.done() {
		if _, ok := s.dotted(2); !ok {
			return false
		}
	}
	return len(toks) > 0
}

// attributeList reports whether toks, what stands between "(*" and "*)", are
// "name [= value] {, name [= value]}" (LRM 5.12).
func attributeList(toks []preprocessor.Token) bool {
	for _, part := range splitTop(toks, token.KindComma) {
		s := &shape{toks: part}
		if s.done() || s.toks[0].Kind != token.KindIdent && s.toks[0].Kind != token.KindKeyword {
			return false
		}
		s.i++
		if !s.done() && (!s.kind(token.KindAssign) || s.done()) {
			return false
		}
	}
	return true
}
