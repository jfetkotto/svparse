package parser

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// splice is one source token: the byte range it occupies.
type splice struct {
	start, end int
	tok        token.Token
}

// splices locates the tokens of src that a mutation may touch. Left out are
// compiler directive lines and everything between a conditional and its
// `endif, which are the preprocessor's business, and attribute instances
// (LRM 5.12), which the tree does not keep.
func splices(src string) []splice {
	toks, _ := lexer.Lex(src)
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	var out []splice
	continued := false
	directive := map[int]bool{}
	depth := 0
	for n, l := range strings.Split(src, "\n") {
		depth += strings.Count(l, "`ifdef") + strings.Count(l, "`ifndef")
		if depth > 0 {
			directive[n] = true
			depth -= strings.Count(l, "`endif")
		}
		if continued || strings.Contains(l, "`") {
			directive[n] = true
			continued = strings.HasSuffix(strings.TrimRight(l, "\r"), "\\")
		}
	}
	attribute := false
	for _, t := range toks {
		switch t.Text {
		case "(*":
			attribute = true
		case "*)":
			attribute = false
			continue
		}
		if attribute {
			continue
		}
		if t.Kind == token.KindEOF || directive[t.Line] || t.Line >= len(starts) {
			continue
		}
		at, col := starts[t.Line], 0
		for _, r := range src[at:] {
			if col >= t.Character {
				break
			}
			col += token.UTF16Width(r)
			at += len(string(r))
		}
		if strings.HasPrefix(src[at:], t.Text) {
			out = append(out, splice{at, at + len(t.Text), t})
		}
	}
	return out
}

func parseSource(path, src string) (any, int) {
	toks, ppErrs := preprocessor.Preprocess(path, src, corpusIncludeResolver{})
	f, errs := Parse(path, toks)
	return f, len(ppErrs) + len(errs)
}

// holds reports whether any string reachable from v contains marker.
func holds(v reflect.Value, marker string, seen map[uintptr]bool) bool {
	switch v.Kind() {
	case reflect.String:
		return strings.Contains(v.String(), marker)
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return false
		}
		seen[v.Pointer()] = true
		return holds(v.Elem(), marker, seen)
	case reflect.Interface:
		return !v.IsNil() && holds(v.Elem(), marker, seen)
	case reflect.Struct:
		for i := range v.NumField() {
			if holds(v.Field(i), marker, seen) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if holds(v.Index(i), marker, seen) {
				return true
			}
		}
	}
	return false
}

// invariantFailures checks one valid source. A name or number changed to a
// marker must show up in the tree (nothing is thrown away), and a ")" put after
// any token must be reported (nothing is skipped over).
func invariantFailures(path, src string) (dropped, accepted []string) {
	if _, n := parseSource(path, src); n != 0 {
		return nil, nil
	}
	for i, s := range splices(src) {
		context := func() string {
			from := max(strings.LastIndexByte(src[:s.start], '\n')+1, s.start-40)
			return strings.TrimSpace(src[from:s.start]) + " «" + s.tok.Text + "»"
		}
		marker := ""
		switch s.tok.Kind {
		case token.KindIdent:
			if !strings.HasPrefix(s.tok.Text, "\\") {
				marker = "zz_mark" + strconv.Itoa(i)
			}
		case token.KindIntLiteral:
			if !strings.Contains(s.tok.Text, "'") {
				marker = "987000" + strconv.Itoa(i)
			}
		}
		if marker != "" {
			f, n := parseSource(path, src[:s.start]+marker+src[s.end:])
			if n == 0 && !holds(reflect.ValueOf(f), marker, map[uintptr]bool{}) {
				dropped = append(dropped, context())
			}
		}
		if _, n := parseSource(path, src[:s.end]+" ) "+src[s.end:]); n == 0 {
			accepted = append(accepted, context())
		}
	}
	return dropped, accepted
}

// TestInvariants holds the whole vendored corpus to both rules. The baseline
// lists how often each file still breaks one; it may only get shorter. Run
// with SVPARSE_SURVEY=1 to see every case, or SVPARSE_SURVEY=<dir> to survey
// other sources (which only logs).
func TestInvariants(t *testing.T) {
	const baselinePath = "../testdata/invariants-baseline.txt"
	root, survey := "../testdata/sv-tests", os.Getenv("SVPARSE_SURVEY")
	other := survey != "" && survey != "1"
	if other {
		root = survey
	}

	want := map[string]string{}
	if data, err := os.ReadFile(baselinePath); err != nil {
		t.Fatal(err)
	} else {
		for _, line := range strings.Split(string(data), "\n") {
			if name, counts, ok := strings.Cut(line, " "); ok && !strings.HasPrefix(line, "#") {
				want[name] = counts
			}
		}
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		dropped, accepted := invariantFailures(rel, string(data))
		if survey != "" {
			for _, c := range dropped {
				t.Logf("DROP\t%s\t%s", rel, c)
			}
			for _, c := range accepted {
				t.Logf("STRAY\t%s\t%s", rel, c)
			}
		}
		if other {
			return nil
		}
		got := ""
		if len(dropped)+len(accepted) > 0 {
			got = fmt.Sprintf("dropped=%d accepted=%d", len(dropped), len(accepted))
		}
		if expected := want[rel]; got != expected {
			t.Errorf("%s: %q, baseline says %q (SVPARSE_SURVEY=1 shows the cases)", rel, got, expected)
		}
		delete(want, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !other {
		for name := range want {
			t.Errorf("the baseline names %s, which is not in the corpus", name)
		}
	}
}
