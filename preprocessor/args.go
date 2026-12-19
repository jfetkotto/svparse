package preprocessor

import "github.com/jfetkotto/svparse/v2/token"

// SplitBalancedArgs consumes toks starting at pos, which must be
// positioned right after an already-consumed opening '(', up to and
// including its matching ')', splitting the tokens in between into
// comma-separated groups. Nesting inside another ( { [ '{ pair -- a
// nested call, an array/bit-select, an assignment-pattern literal --
// isn't split at its own, deeper comma. newPos is the index just past
// the matching ')' (or, if none was found, wherever scanning stopped).
//
// Exported because both this package's own macro-argument/parameter-
// list parsing and svparse/parser's instantiation port-connection/
// parameter-override parsing need the identical splitting shape and
// would otherwise duplicate it.
//
// Returns closed=false if input ran out before a balancing ')' was found
// (malformed/truncated input) -- the caller decides how to report that.
func SplitBalancedArgs(toks []Token, pos int) (groups [][]Token, newPos int, closed bool) {
	depth := 0
	var current []Token
	flush := func() { groups = append(groups, current); current = nil }

	for pos < len(toks) {
		tok := toks[pos]
		if tok.Kind == token.KindEOF {
			return groups, pos, false
		}
		switch tok.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace, token.KindAttrOpen:
			depth++ // "(*" holds a '(' (LRM 22.5.1), so commas in an attribute are not separators
		case token.KindRParen:
			if depth == 0 {
				flush()
				pos++
				return groups, pos, true
			}
			depth--
		case token.KindRBrace, token.KindRBrack, token.KindAttrClose:
			if depth > 0 {
				depth--
			}
		case token.KindComma:
			if depth == 0 {
				flush()
				pos++
				continue
			}
		}
		current = append(current, tok)
		pos++
	}
	return groups, pos, false
}

// splitBalancedArgs adapts SplitBalancedArgs to a tokenSource, the shape
// every call site inside this package already works with. When the list is
// not closed, src.pos is left where it was, just after the '(', so the
// caller can recover there: an unclosed list is what a file holds on every
// keystroke between a macro's "(" and its ")", and what follows it must still
// be read (LRM 22.5.1 ends a list only at its matching ")").
//
// Every caller that recovers reads on from the '(' and may meet another
// unclosed list, so the first one that fails in src works out, once, from
// which positions of src no list closes (p.unclosed): a file of n unclosed
// uses then costs O(n), not one scan to its end per use.
func (p *preprocessor) splitBalancedArgs(src *tokenSource) (groups [][]Token, closed bool) {
	never := p.unclosed[src]
	if never != nil && never[src.pos] {
		return nil, false
	}
	groups, newPos, closed := SplitBalancedArgs(src.toks, src.pos)
	if !closed {
		if never == nil {
			if p.unclosed == nil {
				p.unclosed = map[*tokenSource][]bool{}
			}
			p.unclosed[src] = neverCloses(src.toks)
		}
		return nil, false
	}
	src.pos = newPos
	return groups, true
}

// neverCloses reports, for each position of toks and one past the end,
// whether SplitBalancedArgs started there finds no closing ')'. It follows
// the same count: every opener adds one, and any closer takes one away
// (a ')' at depth 0 closes the list, the others are ignored there). An
// opener is matched by the first closer that brings the count back below
// it, wherever the scan started, so a scan from i either closes at a ')'
// before reaching depth 1, or steps over that opener's group to its match:
// both are known once the later positions are. No scan crosses an EOF
// sentinel.
func neverCloses(toks []Token) []bool {
	match := make([]int32, len(toks)) // index of an opener's closer, or -1
	var open []int32
	unmatched := func() {
		for _, i := range open {
			match[i] = -1
		}
		open = open[:0]
	}
	for i, t := range toks {
		switch t.Kind {
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace, token.KindAttrOpen:
			open = append(open, int32(i))
		case token.KindRParen, token.KindRBrace, token.KindRBrack, token.KindAttrClose:
			if n := len(open); n > 0 {
				match[open[n-1]] = int32(i)
				open = open[:n-1]
			}
		case token.KindEOF:
			unmatched()
		}
	}
	unmatched()
	never := make([]bool, len(toks)+1)
	never[len(toks)] = true
	for i := len(toks) - 1; i >= 0; i-- {
		switch toks[i].Kind {
		case token.KindEOF:
			never[i] = true
		case token.KindRParen:
			never[i] = false
		case token.KindLParen, token.KindLBrace, token.KindLBrack, token.KindTickLBrace, token.KindAttrOpen:
			never[i] = match[i] < 0 || never[match[i]+1]
		default:
			never[i] = never[i+1]
		}
	}
	return never
}

// isEmptyParenGroups reports whether groups is exactly what
// SplitBalancedArgs returns for a bare "()" -- one single empty group --
// which means zero arguments/parameters were actually written, not one
// blank one.
func isEmptyParenGroups(groups [][]Token) bool {
	return len(groups) == 1 && len(groups[0]) == 0
}
