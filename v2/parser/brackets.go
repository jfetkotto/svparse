package parser

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// outsideBrackets are the keywords that never stand between brackets in legal
// source. Reaching one with a bracket open means the bracket was never closed,
// as is usual in a file being typed.
var outsideBrackets = map[string]bool{
	"module": true, "macromodule": true, "package": true, "primitive": true,
	"endmodule": true, "endinterface": true, "endprogram": true, "endpackage": true,
	"endclass": true, "endprimitive": true, "endconfig": true, "endchecker": true,
}

// unitStarts are the keywords that begin something worth protecting from what
// is unclosed before it.
var unitStarts = map[string]bool{
	"module": true, "macromodule": true, "package": true, "primitive": true,
	"interface": true, "program": true, "class": true,
}

// closeUnbalanced returns toks with the missing closing brackets added, before
// a closer of an outer bracket or a keyword of outsideBrackets, and an error
// for the first of each such group. Everything that scans for a matching bracket then stops
// there, so an unclosed one cannot swallow the declarations after it. Where no
// further unit follows there is nothing to protect, and the scanners' own
// recovery and messages are left alone. toks is returned as it is when nothing
// is added.
func closeUnbalanced(toks []preprocessor.Token) ([]preprocessor.Token, []Error) {
	var (
		open []preprocessor.Token
		out  []preprocessor.Token // nil until something is added
		errs []Error
		// count is how many of each kind are open, so that a stray closer
		// does not search the whole stack.
		count = map[token.Kind]int{}
	)
	closes := map[token.Kind][]token.Kind{
		token.KindRParen:    {token.KindLParen},
		token.KindRBrack:    {token.KindLBrack},
		token.KindRBrace:    {token.KindLBrace, token.KindTickLBrace},
		token.KindAttrClose: {token.KindAttrOpen},
	}
	lastStart := -1
	for i, t := range toks {
		if t.Kind == token.KindKeyword && unitStarts[t.Text] {
			lastStart = i
		}
	}
	// add closes missing, the innermost first, before toks[i].
	add := func(i int, missing []preprocessor.Token, at preprocessor.Token) {
		if out == nil {
			out = append(make([]preprocessor.Token, 0, len(toks)+len(missing)), toks[:i]...)
		}
		first := missing[0]
		errs = append(errs, Error{File: first.File, Line: first.Line, Character: first.Character, Message: "unclosed " + describeTok(first)})
		for j := len(missing) - 1; j >= 0; j-- {
			out = append(out, closer(missing[j], at))
		}
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.Kind == token.KindAttrOpen && i+1 < len(toks) && toks[i+1].Kind == token.KindRParen:
			// "(*)", an event control of everything.
			if out != nil {
				out = append(out, t, toks[i+1])
			}
			i++
			continue
		case t.Kind == token.KindLParen || t.Kind == token.KindLBrack || t.Kind == token.KindLBrace ||
			t.Kind == token.KindTickLBrace || t.Kind == token.KindAttrOpen:
			open = append(open, t)
			count[t.Kind]++
		case closes[t.Kind] != nil && slices.ContainsFunc(closes[t.Kind], func(k token.Kind) bool { return count[k] > 0 }):
			for j := len(open) - 1; j >= 0; j-- {
				if slices.Contains(closes[t.Kind], open[j].Kind) {
					if j+1 < len(open) && i < lastStart {
						add(i, open[j+1:], t)
					}
					for _, o := range open[j:] {
						count[o.Kind]--
					}
					open = open[:j]
					break
				}
			}
		case t.Kind == token.KindKeyword && len(open) > 0 && outsideBrackets[t.Text] && i <= lastStart:
			add(i, open, t)
			open = open[:0]
			clear(count)
		}
		if out != nil {
			out = append(out, t)
		}
	}
	if out == nil {
		return toks, nil
	}
	return out, errs
}

// closer is the missing partner of open, placed where it was found missing. It
// has the kind of one and no text: see added.
func closer(open, at preprocessor.Token) preprocessor.Token {
	c := at
	c.Text = ""
	switch open.Kind {
	case token.KindLParen:
		c.Kind = token.KindRParen
	case token.KindLBrack:
		c.Kind = token.KindRBrack
	case token.KindAttrOpen:
		c.Kind = token.KindAttrClose
	default:
		c.Kind = token.KindRBrace
	}
	return c
}

// added reports whether t stands for a bracket that is missing from the
// source, for the scanners that say what was left unclosed.
func added(t preprocessor.Token) bool {
	return t.Text == "" && (t.Kind == token.KindRParen || t.Kind == token.KindRBrack ||
		t.Kind == token.KindRBrace || t.Kind == token.KindAttrClose)
}
