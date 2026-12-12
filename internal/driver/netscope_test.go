package driver

import (
	"strings"
	"testing"
)

// An implicit net belongs to the scope that implies it, from there on (LRM
// 6.10).
func TestImplicitNetScope(t *testing.T) {
	const sub = "module s(input wire i, output wire o); endmodule\n"
	for name, tc := range map[string]struct {
		body string
		want string // "" for no diagnostic, else a severity and part of a message
	}{
		"used after":          {"s u(.o(k)); wire y = k;", ""},
		"in its block":        {"if (1) begin : g s u(.o(k)); wire y = k; end", ""},
		"block sees outer":    {"s u(.o(k)); if (1) begin : g wire y = k; assign k = 1'b0; end", ""},
		"block connection":    {"if (1) begin : g s u(.i(k)); end wire y = k;", `error "k" is not declared`},
		"block operand":       {"if (1) begin : g s u(.i(k | 1'b0)); end wire y = k;", `error "k" is not declared`},
		"block assign":        {"if (1) begin : g assign k = 1'b0; end wire y = k;", `error "k" is not declared`},
		"other block":         {"if (1) begin : g s u(.o(k)); end if (1) begin : h wire y = k; end", `error "k" is not declared`},
		"read before implied": {"wire y = k; s u(.o(k));", `error "k" is not declared`},
		"declared after":      {"s u(.i(k)); wire k;", `error "k" is used before its declaration`},
		"operand then wire":   {"s u(.i(k | 1'b0)); wire k;", `error "k" is used before its declaration`},
		"assign then wire":    {"assign k = 1'b0; wire k;", `error "k" is used before its declaration`},
		"later outside block": {"if (1) begin : g s u(.i(k)); end wire k;", `warning "k" is declared later`},
		"declared first":      {"wire k; if (1) begin : g s u(.i(k)); end", ""},
		"port":                {"", ""},
	} {
		got := strings.Join(checkSource(t, sub+"module top; "+tc.body+" endmodule"), "\n")
		if tc.want == "" {
			if got != "" {
				t.Errorf("%s: %s", name, got)
			}
			continue
		}
		sev, msg, _ := strings.Cut(tc.want, " ")
		if !strings.HasPrefix(got, sev) || !strings.Contains(got, msg) {
			t.Errorf("%s: %q, want %s", name, got, tc.want)
		}
	}
}

// A non-ANSI port is declared by the header, wherever its direction comes.
func TestNonANSIPortUsedBeforeDirection(t *testing.T) {
	got := checkSource(t, `module s(input wire i); endmodule
module top(a, b); s u(.i(a)); assign b = a; input a; output b; wire b; endmodule`)
	if len(got) != 0 {
		t.Error(got)
	}
}
