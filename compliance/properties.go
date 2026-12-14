// Checks on the parser that hold for any source, whatever its suite expects.
package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/splice"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// rootResolver resolves `include next to the including file, both relative to
// a corpus root.
type rootResolver string

func (r rootResolver) Resolve(included, from string) (text, path string, err error) {
	path = filepath.Join(filepath.Dir(from), included)
	data, err := os.ReadFile(filepath.Join(string(r), path))
	return string(data), path, err
}

func parseText(root, rel, src string) (*ast.File, int) {
	toks, ppErrs := preprocessor.Preprocess(rel, src, rootResolver(root))
	f, errs := parser.Parse(rel, toks)
	return f, len(ppErrs) + len(errs)
}

func countParseErrors(root, rel string) int {
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		panic(err)
	}
	_, n := parseText(root, rel, string(data))
	return n
}

// tokenInvariants checks a source that parses cleanly. A name or number
// changed to a marker must show up in the tree (nothing is thrown away), and a
// ")" put after any token must be reported (nothing is skipped over).
func tokenInvariants(root, rel string) (dropped, accepted []string) {
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		panic(err)
	}
	src := string(data)
	if _, n := parseText(root, rel, src); n != 0 {
		return nil, nil
	}
	for i, s := range splice.Tokens(src) {
		context := func() string {
			from := max(strings.LastIndexByte(src[:s.Start], '\n')+1, s.Start-40)
			return strings.TrimSpace(src[from:s.Start]) + " «" + s.Tok.Text + "»"
		}
		marker := ""
		switch s.Tok.Kind {
		case token.KindIdent:
			if !strings.HasPrefix(s.Tok.Text, "\\") {
				marker = "zz_mark" + strconv.Itoa(i)
			}
		case token.KindIntLiteral:
			if !strings.Contains(s.Tok.Text, "'") {
				marker = "987000" + strconv.Itoa(i)
			}
		}
		if marker != "" {
			f, n := parseText(root, rel, src[:s.Start]+marker+src[s.End:])
			if n == 0 && !holds(reflect.ValueOf(f), marker, map[uintptr]bool{}) {
				dropped = append(dropped, context())
			}
		}
		if _, n := parseText(root, rel, src[:s.End]+" ) "+src[s.End:]); n == 0 {
			accepted = append(accepted, context())
		}
	}
	return dropped, accepted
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
