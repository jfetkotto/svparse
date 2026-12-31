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

// blockEnds are the keywords closing a construct that never stand between
// "(" or "[". Between braces some do: a cross body declares functions, and the
// code blocks of a randsequence hold statements. Only "endgroup" and
// "endclocking" are never there.
var blockEnds = map[string]bool{
	"endfunction": true, "endtask": true, "endgroup": true, "endclocking": true,
	"endproperty": true, "endsequence": true, "endspecify": true, "endgenerate": true,
}

// operandWanted are the tokens that something must follow, which a declaration
// on the next line cannot be.
var operandWanted = map[string]bool{
	"=": true, "<=": true, "+": true, "-": true, "*": true, "/": true, "&": true,
	"|": true, "^": true, "&&": true, "||": true, "==": true, "!=": true,
	"?": true, ".": true, "#": true, "assign": true,
}

// startsItem recognizes a new item on a new line. At an argument
// boundary, a same-line declaration can also interrupt the call. A
// complete type can itself be an argument (LRM A.8.2, 20.6.2), so leave
// it in the call even if only the closing parenthesis is missing.
func startsItem(toks []preprocessor.Token, i int, inCall bool) bool {
	t, prev := toks[i], toks[i-1]
	if t.Kind != token.KindKeyword {
		return false
	}
	atArgument := inCall && (prev.Kind == token.KindLParen || prev.Kind == token.KindComma)
	if onSameLine(prev, t) {
		if !atArgument || endsType(toks, i) {
			return false
		}
	} else {
		switch t.Text {
		case "assign", "initial", "always", "always_comb", "always_ff", "always_latch", "typedef", "class":
			return true
		}
	}
	if !dataTypeKeywords[t.Text] || i+1 >= len(toks) {
		return false
	}
	next := toks[i+1]
	// At a call boundary a net can have an explicit data type and a
	// delay before its name (LRM A.2.1.3, A.2.2.3), even across lines.
	if atArgument && netTypeKeywords[t.Text] {
		if dataTypeKeywords[next.Text] && !netTypeKeywords[next.Text] && !nonTypeNameQualifiers[next.Text] && i+2 < len(toks) {
			next = toks[i+2]
		}
		if next.Kind == token.KindHash {
			return true
		}
	}
	// A name or a dimension: "int'(x)" and "type(x)" are expressions.
	return next.Kind == token.KindIdent || next.Kind == token.KindLBrack || next.Text == "signed" || next.Text == "unsigned"
}

// endsType reports whether toks[i], a built-in type keyword, begins a data type
// that ends at the next ';' or ',': a keyword, its signing and packed dimensions
// (LRM A.2.2.1 data_type). After "=" that is the default of a type parameter
// written on the next line, as A.2.1.1 type_assignment and param_assignment
// allow ("localparam type T =" then "logic [7:0];"), not a new declaration,
// which names what it declares. Only that exact form is taken as a
// continuation, so an unfinished "=" before a declaration still ends there.
func endsType(toks []preprocessor.Token, i int) bool {
	end := min(len(toks), i+lookAhead)
	i++
	for i < end && (toks[i].Text == "signed" || toks[i].Text == "unsigned") {
		i++
	}
	for i < end && toks[i].Kind == token.KindLBrack {
		depth := 0
		for ; i < end; i++ {
			switch toks[i].Kind {
			case token.KindSemi:
				return false // an unclosed dimension
			case token.KindLBrack:
				depth++
			case token.KindRBrack:
				depth--
			}
			if depth == 0 {
				break
			}
		}
		i++
	}
	return i < end && (toks[i].Kind == token.KindSemi || toks[i].Kind == token.KindComma)
}

// lookAhead bounds how far endsInSemi looks.
const lookAhead = 100

// endsInSemi reports whether a ';' comes before whatever would continue or
// close the bracket around toks[i], as it cannot between "(" or "[". Only a
// declaration's length is looked at, so that a long broken list costs no more
// than its length.
func endsInSemi(toks []preprocessor.Token, i int) bool {
	depth := 0
	for end := min(len(toks), i+lookAhead); i < end; i++ {
		switch toks[i].Kind {
		case token.KindLParen, token.KindLBrack, token.KindLBrace, token.KindTickLBrace, token.KindAttrOpen:
			depth++
		case token.KindRParen, token.KindRBrack, token.KindRBrace, token.KindAttrClose:
			if depth == 0 {
				return false
			}
			depth--
		case token.KindComma:
			if depth == 0 {
				return false
			}
		case token.KindSemi:
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

// splitSpacedStar returns toks with the "*)" that follows "@(" or "@" read as
// "*" and ")". White space may separate the tokens of an event control "@( * )" (LRM
// A.6.5 event_control, 9.4.2.2), but the lexer reads "*)" as the end of an
// attribute instance, so "@( *)" would leave its "(" open for every scan that
// matches brackets. Splitting it here gives them all the form they handle. toks
// is returned as it is when there is none.
func splitSpacedStar(toks []preprocessor.Token) []preprocessor.Token {
	found := false
	for i := 1; i < len(toks); i++ {
		if isSpacedStar(toks, i) {
			found = true
			break
		}
	}
	if !found {
		return toks
	}
	out := make([]preprocessor.Token, 0, len(toks)+1)
	for i, t := range toks {
		if i >= 1 && isSpacedStar(toks, i) {
			star, rparen := t, t
			star.Kind, star.Text = token.KindMul, "*"
			rparen.Kind, rparen.Text, rparen.Character = token.KindRParen, ")", t.Character+1
			out = append(out, star, rparen)
			continue
		}
		out = append(out, t)
	}
	return out
}

// isSpacedStar reports whether toks[i] is the "*)" of "@( *)" or of "@*)", where
// the ")" belongs to a bracket around the event control (no legal input has
// "@*" directly before ")" otherwise, since "@*" is followed by a statement).
func isSpacedStar(toks []preprocessor.Token, i int) bool {
	if toks[i].Kind != token.KindAttrClose {
		return false
	}
	return toks[i-1].Kind == token.KindAt || i >= 2 && toks[i-1].Kind == token.KindLParen && toks[i-2].Kind == token.KindAt
}

// closeUnbalanced returns toks with the missing closing brackets added, before
// a closer of an outer bracket or a keyword of outsideBrackets or blockEnds,
// and an error for the first of each such group. A line that plainly begins a
// new item also ends an unfinished one before it: before the item's own ';'
// when it has one, or else with a ';' added. Everything that scans for a
// matching bracket then stops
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
		// forDepth is the depth of the "(" of a for header, which does hold
		// semicolons, or 0.
		forDepth int
		rhsCall  bool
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
		errs = append(errs, Error{Clause: "A.1", File: first.File, Line: first.Line, Character: first.Character, Message: "unclosed " + describeTok(first)})
		for j := len(missing) - 1; j >= 0; j-- {
			out = append(out, closer(missing[j], at))
		}
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if len(open) < forDepth {
			forDepth = 0
		}
		inCall := rhsCall && len(open) > 0 && open[len(open)-1].Kind == token.KindLParen && count[token.KindLBrace] == 0
		if i > 0 && startsItem(toks, i, inCall) {
			// A brace may hold items (a constraint or covergroup body); an
			// assignment pattern's "'{" holds only values, so a line that
			// starts an item ends it as it ends "(" and "[".
			inner := len(open) > 0 && forDepth == 0 && open[len(open)-1].Kind != token.KindLBrace && endsInSemi(toks, i)
			switch {
			case inner && toks[i-1].Kind == token.KindSemi:
				// The unfinished item has its own ';': close the brackets
				// before it, so whatever stops at the ';' finds them closed.
				if out != nil {
					out = out[:len(out)-1]
				}
				add(i-1, open, toks[i-1])
				open = open[:0]
				clear(count)
				out = append(out, toks[i-1])
			case inner:
				add(i, open, t)
				open = open[:0]
				clear(count)
				out = append(out, semi(t))
			case len(open) == 0 && operandWanted[toks[i-1].Text] && !(toks[i-1].Kind == token.KindAssign && endsType(toks, i)):
				if out == nil {
					out = append(make([]preprocessor.Token, 0, len(toks)+1), toks[:i]...)
				}
				prev := toks[i-1]
				errs = append(errs, Error{Clause: "A.1", File: prev.File, Line: prev.Line, Character: prev.Character, Message: "unfinished item after " + describeTok(prev)})
				out = append(out, semi(t))
			}
		}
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
			if len(open) == 0 {
				// Only extend same-line recovery inside "= f(" or "= $f("
				// (LRM A.8.2). A type and name are expected together in a
				// port list or a subroutine header (A.1.3, A.2.6).
				rhsCall = t.Kind == token.KindLParen && i >= 2 && toks[i-2].Kind == token.KindAssign &&
					(toks[i-1].Kind == token.KindIdent || toks[i-1].Kind == token.KindSystemIdent)
			}
			if forDepth == 0 && t.Kind == token.KindLParen && i > 0 && toks[i-1].Text == "for" {
				forDepth = len(open) + 1
			}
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
		case t.Kind == token.KindKeyword && len(open) > 0 && (outsideBrackets[t.Text] && i <= lastStart ||
			blockEnds[t.Text] && (t.Text == "endgroup" || t.Text == "endclocking" || !braced(open))):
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

// braced reports whether any brace is open.
func braced(open []preprocessor.Token) bool {
	return slices.ContainsFunc(open, func(t preprocessor.Token) bool {
		return t.Kind == token.KindLBrace || t.Kind == token.KindTickLBrace
	})
}

// semi is a ';' placed before at to end an unfinished item, marked as closer
// marks its brackets.
func semi(at preprocessor.Token) preprocessor.Token {
	at.Kind, at.Text = token.KindSemi, ""
	return at
}

// added reports whether t stands for a bracket that is missing from the
// source, for the scanners that say what was left unclosed.
func added(t preprocessor.Token) bool {
	return t.Text == "" && (t.Kind == token.KindRParen || t.Kind == token.KindRBrack ||
		t.Kind == token.KindRBrace || t.Kind == token.KindAttrClose)
}
