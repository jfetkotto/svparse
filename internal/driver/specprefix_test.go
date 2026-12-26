package driver

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A class of a package and one of the compilation unit can be named with
// "pk::" and "$unit::" in front (LRM 26.3, 3.12.1), which finds it though the
// scope around has something else of its name. The tables of classes with
// parameters are read with each, and say the same.

var classUse = regexp.MustCompile(`(extends |class |begin |\); |[\w:.$])?\b([A-Z]\w*)( ?#\(|::| \w+;|\))`)

// typeDecl is the declaration of a type of a capital name.
var typeDecl = regexp.MustCompile(`typedef [^;]*\b([A-Z]\w*);|type ([A-Z]\w*) =`)

// qualify writes prefix before the classes names of src where they are used
// as a type or before "::". A base class and a type that begins a statement are
// left as they are with "$unit::", which the parser does not read there yet (bugfix/unit-scope-not-parsed on the roadmap).
func qualify(src, prefix string, names []string) string {
	local := map[string]bool{}
	for _, x := range typeDecl.FindAllStringSubmatch(src, -1) {
		local[x[1]+x[2]] = true
	}
	return classUse.ReplaceAllStringFunc(src, func(s string) string {
		x := classUse.FindStringSubmatch(s)
		if use := strings.TrimSpace(x[3]); local[x[2]] && use != "#(" && use != "::" {
			return s // a type of the class it is in
		}
		for _, n := range names {
			if n == x[2] && x[1] != "class " && (x[1] == "" || strings.HasSuffix(x[1], " ") && prefix != "$unit::") {
				return x[1] + prefix + x[2] + x[3]
			}
		}
		return s
	})
}

// shadow declares each of names as something else.
func shadow(names []string, class bool) string {
	if class {
		return "class " + strings.Join(names, "; endclass class ") + "; endclass "
	}
	return "int " + strings.Join(names, ", ") + "; "
}

// A base class is the one its package has, whatever the class around has of the
// name (LRM 8.13, 26.3).
func TestBaseClassOfAPackage(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"package p; class C; int x; endclass endpackage module m; int C; class E extends p::C; endclass E e; initial e.x = 1; endmodule", ""},
		{"package p; class C; int x; endclass int v; endpackage module m; class v; endclass class E extends p::v; endclass E e; endmodule", `1: "v" is a variable, not a type (6.18)`},
		{"class C; endclass module m; int C; class E extends C; endclass E e; endmodule", `1: class "E" extends "C", which is a variable, not a class (8.13)`},
	} {
		_, got := throughMessages(t, false, tc.src)
		if len(got) == 0 != (tc.want == "") || tc.want != "" && !slices.Contains(got, tc.want) {
			t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
		}
	}
}
