// Package ident holds the rule for when two identifiers name the same thing.
package ident

import "github.com/jfetkotto/svparse/v2/token"

// Canon is the spelling an identifier is compared and looked up by. An escaped
// identifier names what the simple identifier of the same characters names
// (LRM 5.6.1: "\cpu3 " is cpu3; neither the backslash nor the white space that
// ends it is part of the name), so its backslash is dropped. A name as written
// in the source, such as an ast.Ident's Name, keeps the backslash and no
// trailing white space.
//
// The backslash is dropped when the next character can start a simple
// identifier (a letter or "_"). The rest then either spells a simple
// identifier, or holds a character none has ("\a+b ") and so equals no other
// name; and a name built from an identifier and a select, such as the
// instance array element "\g[0]", compares as the element g[0]. An escaped
// name that starts otherwise keeps its backslash: in particular a "$" name is
// a system name, which shall not be escaped (LRM 5.6.3, footnote 55), so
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
	if len(name) > 1 && name[0] == '\\' && token.IsIdentStart(rune(name[1])) {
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
