package preprocessor

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/token"
)

// Reserved words of IEEE 1364-2005 (Table 19-1), the base of the legacy
// keyword sets that `begin_keywords selects (LRM 22.14).
const verilog2005Keywords = `always and assign automatic begin buf bufif0 bufif1 case casex casez cell cmos
config deassign default defparam design disable edge else end endcase endconfig endfunction endgenerate
endmodule endprimitive endspecify endtable endtask event for force forever fork function generate genvar
highz0 highz1 if ifnone incdir include initial inout input instance integer join large liblist library
localparam macromodule medium module nand negedge nmos nor noshowcancelled not notif0 notif1 or output
parameter pmos posedge primitive pull0 pull1 pulldown pullup pulsestyle_onevent pulsestyle_ondetect rcmos
real realtime reg release repeat rnmos rpmos rtran rtranif0 rtranif1 scalared showcancelled signed small
specify specparam strong0 strong1 supply0 supply1 table task time tran tranif0 tranif1 tri tri0 tri1 triand
trior trireg unsigned use uwire vectored wait wand weak0 weak1 while wire wor xnor xor`

const (
	configKeywords = "cell config design endconfig incdir include instance liblist library use"
	// Added by 1364-2001 over 1364-1995.
	verilog2001Additions = "automatic endgenerate generate genvar localparam signed unsigned " +
		"noshowcancelled showcancelled pulsestyle_onevent pulsestyle_ondetect " + configKeywords
)

// The words each later revision of IEEE 1800 reserved (LRM Tables 22-4 and
// 22-5).
const (
	sv2009Additions = "accept_on checker endchecker eventually global implies let nexttime reject_on " +
		"restrict s_always s_eventually s_nexttime s_until s_until_with strong sync_accept_on " +
		"sync_reject_on unique0 until until_with untyped weak"
	sv2012Additions = "implements interconnect nettype soft"
)

// reservedWords returns whether a word is reserved in the `begin_keywords
// version string, or nil when every keyword of this lexer is, as in the latest
// versions, or when the version is unknown. LRM 22.14.
func reservedWords(version string) func(string) bool {
	var later string
	switch version {
	case "1800-2005":
		later = sv2009Additions + " " + sv2012Additions
	case "1800-2009":
		later = sv2012Additions
	default:
		set := legacyKeywords(version)
		if set == nil {
			return nil
		}
		return func(w string) bool { return set[w] }
	}
	words := strings.Fields(later)
	return func(w string) bool { return !slices.Contains(words, w) }
}

// legacyKeywords returns the reserved words of a 1364 version, or nil for any
// other version string.
func legacyKeywords(version string) map[string]bool {
	set := map[string]bool{}
	add := func(words string) {
		for _, w := range strings.Fields(words) {
			set[w] = true
		}
	}
	remove := func(words string) {
		for _, w := range strings.Fields(words) {
			delete(set, w)
		}
	}
	add(verilog2005Keywords)
	switch version {
	case "1364-2005":
	case "1364-2001":
		remove("uwire")
	case "1364-2001-noconfig":
		remove("uwire " + configKeywords)
	case "1364-1995":
		remove("uwire " + verilog2001Additions)
	default:
		return nil
	}
	return set
}

// handleBeginKeywords starts a region in which only a legacy version's
// reserved words are keywords: the others (`logic`, `bit`, ...) are plain
// identifiers there (LRM 22.14).
func (p *preprocessor) handleBeginKeywords(directiveTok Token, src *tokenSource) {
	arg := p.collectLogicalLine(directiveTok, src, directiveTok.Line).toks
	var set func(string) bool
	if p.designDepth > 0 {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.14", "`begin_keywords is illegal inside a design element")
	}
	if len(arg) == 1 && arg[0].Kind == token.KindStringLiteral {
		if v, ok := unquote(arg[0].Text); ok {
			set = reservedWords(v)
			if !knownKeywordVersions[v] {
				p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.14", "`begin_keywords names no keyword set: %q", v)
			}
		}
	} else {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.14", "`begin_keywords takes a version string")
	}
	p.keywords = append(p.keywords, set)
}

// handleEndKeywords ends the innermost `begin_keywords region.
// It takes no argument, so anything after it on the line is ordinary source.
func (p *preprocessor) handleEndKeywords(directiveTok Token) {
	if len(p.keywords) == 0 {
		p.errorf(directiveTok.File, directiveTok.Line, directiveTok.Character, "22.14", "`end_keywords with no matching `begin_keywords")
		return
	}
	p.keywords = p.keywords[:len(p.keywords)-1]
}

// knownKeywordVersions are the version strings `begin_keywords accepts (LRM
// 22.14, Table 22-1 and the legacy sets).
var knownKeywordVersions = map[string]bool{
	"1364-1995": true, "1364-2001": true, "1364-2001-noconfig": true, "1364-2005": true,
	"1800-2005": true, "1800-2009": true, "1800-2012": true, "1800-2017": true, "1800-2023": true,
}

// emit appends tok to the output, demoting a keyword that the current
// `begin_keywords region does not reserve to an identifier.
func (p *preprocessor) emit(tok Token) {
	p.settle(&tok)
	if tok.Kind == token.KindKeyword {
		last, _ := p.last()
		p.trackDesignElement(tok, last.Text)
	}
	p.put(tok)
}

// settle gives a token what the directives in force say about it: a keyword
// the current `begin_keywords region does not reserve becomes an identifier
// (LRM 22.14), and the keyword that opens a module, interface or program
// takes the `default_nettype and `unconnected_drive in force (LRM 22.8, 22.9).
func (p *preprocessor) settle(tok *Token) {
	if tok.Kind == token.KindKeyword && len(p.keywords) > 0 {
		if !p.reserved(*tok) {
			tok.Kind = token.KindIdent
			tok.Demoted = true
		}
	}
	if tok.Kind == token.KindKeyword {
		switch tok.Text {
		case "module", "macromodule", "interface", "program":
			tok.Nettype, tok.Drive = p.nettype, p.drive
			// Unless the file has said itself, the element depends on what the
			// files before it left.
			if p.references != nil {
				for _, name := range [...]string{nettypeName, driveName} {
					if !p.written[name] {
						p.references[name] = true
					}
				}
			}
		}
	}
}

// reserved reports whether tok is a keyword that the `begin_keywords region in
// force, if any, reserves (LRM 22.14).
func (p *preprocessor) reserved(tok Token) bool {
	if tok.Kind != token.KindKeyword || len(p.keywords) == 0 {
		return tok.Kind == token.KindKeyword
	}
	set := p.keywords[len(p.keywords)-1]
	return set == nil || set(tok.Text)
}

// outChunk is the number of tokens in each chunk of output after the first.
const outChunk = 16384

// put appends tok to the output. The first chunk has room for the file's own
// tokens, which is all most files make; one that fills up is set aside and a
// new one started, and output joins them once at the end. Growing one slice
// instead copied what was already there each time: a file that is mostly
// includes (uvm_pkg.sv, 278,000 tokens of 88 bytes) copied its output about
// five times over by append's growth, twice by doubling.
func (p *preprocessor) put(tok Token) {
	if p.split != 0 || p.joining != nil {
		p.endJoin()
	}
	if len(p.out) == cap(p.out) && cap(p.out) > 0 {
		p.done = append(p.done, p.out)
		p.out = make([]Token, 0, outChunk)
	}
	tok.layout = 0
	p.out = append(p.out, tok)
}

// beforeLast is the text of the token put before the last one, if any.
func (p *preprocessor) beforeLast() string {
	n := len(p.out)
	if n > 1 {
		return p.out[n-2].Text
	}
	if d := len(p.done); d > 0 { // chunks set aside are full
		c := p.done[d-1]
		return c[len(c)-2+n].Text
	}
	return ""
}

// setLast replaces the token put last, which there must be.
func (p *preprocessor) setLast(tok Token) {
	tok.layout = 0
	out := p.out
	if len(out) == 0 {
		out = p.done[len(p.done)-1]
	}
	out[len(out)-1] = tok
}

// last is the token put last, if any.
func (p *preprocessor) last() (Token, bool) {
	if n := len(p.out); n > 0 {
		return p.out[n-1], true
	}
	if n := len(p.done); n > 0 {
		c := p.done[n-1]
		return c[len(c)-1], true
	}
	return Token{}, false
}

// output is every token put, in one slice.
func (p *preprocessor) output() []Token {
	if len(p.done) == 0 {
		return p.out
	}
	n := len(p.out)
	for _, c := range p.done {
		n += len(c)
	}
	all := make([]Token, 0, n)
	for _, c := range p.done {
		all = append(all, c...)
	}
	all = append(all, p.out...)
	p.done = nil
	return all
}
