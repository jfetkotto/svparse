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
	arg := p.collectLogicalLine(src, directiveTok.Line)
	var set func(string) bool
	if len(arg) == 1 && arg[0].Kind == token.KindStringLiteral {
		if v, ok := unquote(arg[0].Text); ok {
			set = reservedWords(v)
		}
	}
	p.keywords = append(p.keywords, set)
}

// handleEndKeywords ends the innermost `begin_keywords region.
// It takes no argument, so anything after it on the line is ordinary source.
func (p *preprocessor) handleEndKeywords() {
	if len(p.keywords) > 0 {
		p.keywords = p.keywords[:len(p.keywords)-1]
	}
}

// emit appends tok to the output, demoting a keyword that the current
// `begin_keywords region does not reserve to an identifier.
func (p *preprocessor) emit(tok Token) {
	if tok.Kind == token.KindKeyword && len(p.keywords) > 0 {
		if set := p.keywords[len(p.keywords)-1]; set != nil && !set(tok.Text) {
			tok.Kind = token.KindIdent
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
	p.trackDesignElement(tok)
	if len(p.out) == cap(p.out) {
		// Doubled, not the quarter append adds to a large slice: a file
		// that is mostly includes (uvm_pkg.sv, 278,000 tokens of 88 bytes)
		// otherwise copies its output about five times over.
		grown := make([]Token, len(p.out), max(2*cap(p.out), 1024))
		copy(grown, p.out)
		p.out = grown
	}
	p.out = append(p.out, tok)
}
