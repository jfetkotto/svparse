// Package ident holds the rule for when two identifiers name the same thing.
package ident

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/token"
)

// Canon is the spelling an identifier is compared and looked up by. An escaped
// identifier names what the simple identifier of the same characters names
// (LRM 5.6.1: "\cpu3 " is cpu3; neither the backslash nor the white space that
// ends it is part of the name), so its backslash is dropped. A name as written
// in the source, such as an ast.Ident's Name, keeps the backslash and no
// trailing white space.
//
// The backslash is dropped only when the rest spells a simple identifier.
// Any other escaped name ("\a+b ", "\g[0] ") is one identifier made of all
// its characters, which no simple identifier, and no select of an array
// element, can name, so it keeps its backslash. In particular a "$" name is a
// system name, which shall not be escaped (LRM 5.6.3, footnote 55), so
// "\$unit " is not $unit. Canon is idempotent, so a key made from a key is
// the same key.
//
// An escaped keyword ("\int ") is a user-defined identifier (LRM 5.6.1), never
// the keyword. Its canonical spelling is the keyword's, which only a
// declaration or a lookup holds, so a test for a keyword is made on the
// spelling as written, never on Canon's result.
//
// An unescaped name is returned as it is, and no name allocates.
func Canon(name string) string {
	if len(name) > 1 && name[0] == '\\' && token.IsIdentifier(name[1:]) {
		return name[1:]
	}
	return name
}

// Same reports whether a and b name the same identifier (LRM 5.6.1).
func Same(a, b string) bool { return a == b || Canon(a) == Canon(b) }

// Bare is the identifier itself, without the backslash of an escaped one
// (LRM 5.6.1): what a name is as a value, such as an enum member's name()
// (LRM 6.19.5.6). Unlike Canon it drops the backslash of every escaped name,
// "\a+b " included.
func Bare(name string) string {
	if len(name) > 1 && name[0] == '\\' {
		return name[1:]
	}
	return name
}

// Elem is the name of the element sel ("[2]", "[0][1]") of the array called
// name. An escaped name is ended by a space first, as it is written (LRM
// 5.6.1): "\g [0]" is element 0 of \g, while "\g[0]" is the one identifier
// whose characters are g[0], which names no element.
func Elem(name, sel string) string {
	if len(name) > 0 && name[0] == '\\' && strings.IndexAny(name, " \t\r\n") < 0 {
		return name + " " + sel
	}
	return name + sel
}

// Name is the identifier in a, a name perhaps followed by the selects of an array
// element as Elem writes them: u for "u[1]", \u for "\u [1]".
func Name(a string) string {
	if id, sel := splitElem(a); sel != "" || len(id) > 0 && id[0] == '\\' {
		return id
	}
	id, _, _ := strings.Cut(a, "[")
	return id
}

// SamePath reports whether a and b, each an identifier perhaps followed by the
// selects of an array element as Elem writes them ("u[1]", "\u [1]"), name
// the same instance or block. The identifiers are compared as Same does and
// the selects as written, so "g[0]" is "\g [0]" and never "\g[0]".
func SamePath(a, b string) bool {
	if a == b {
		return true
	}
	ia, ra := splitElem(a)
	ib, rb := splitElem(b)
	ca, cb := Canon(ia), Canon(ib)
	if len(ca)+len(ra) != len(cb)+len(rb) {
		return false
	}
	// ca+ra == cb+rb, without building either.
	if len(ca) <= len(cb) {
		return cb[:len(ca)] == ca && cb[len(ca):] == ra[:len(cb)-len(ca)] && ra[len(cb)-len(ca):] == rb
	}
	return ca[:len(cb)] == cb && ca[len(cb):] == rb[:len(ca)-len(cb)] && rb[len(ca)-len(cb):] == ra
}

// ElemOf reports whether a, written as SamePath reads it, is an element of
// the array called name: "g[0]" or "\g [0]" of g or \g, never "\g[0]".
func ElemOf(a, name string) bool {
	id, rest := splitElem(a)
	if rest == "" {
		if len(id) == 0 || id[0] == '\\' {
			return false // an escaped identifier holds its brackets
		}
		i := strings.IndexByte(id, '[')
		if i <= 0 {
			return false
		}
		id, rest = id[:i], id[i:]
	}
	return rest[0] == '[' && Same(id, name)
}

// splitElem splits an escaped name with selects after it at the white space
// that ends the identifier: "\g [0]" is \g and [0]. Any other name is all
// identifier, or for a simple one identifier and selects together.
func splitElem(s string) (id, sel string) {
	if len(s) > 0 && s[0] == '\\' {
		if i := strings.IndexAny(s, " \t\r\n"); i >= 0 {
			return s[:i], strings.TrimLeft(s[i:], " \t\r\n")
		}
	}
	return s, ""
}

// Keyword reports whether name, as written, is a reserved word (LRM 5.6.2,
// Annex B). An escaped name never is: "\int " is a user-defined identifier
// (LRM 5.6.1).
func Keyword(name string) bool { return token.Keywords[name] }
