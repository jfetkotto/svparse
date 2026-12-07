package elab

import (
	"fmt"
	"sort"
	"strings"
	"unsafe"
)

// SpecializationKey identifies what the node looks like to an analysis that
// binds its body: the declaration it comes from and the values of every
// parameter and genvar in scope. Two nodes with the same key bind every
// expression to the same types, so an analysis whose result depends on nothing
// else (its findings are reported by source position) need run on one of them.
// A module instantiated fifty times with the same parameters is analysed once.
// "" means the node cannot be keyed and must be analysed.
func (n *Node) SpecializationKey() string {
	if n.Env == nil {
		return ""
	}
	var decl any = n.Decl
	if n.Def != nil {
		decl = n.Def
	}
	if decl == nil {
		return ""
	}
	// Values are keyed by a hash of their bits, not their text: a wide
	// configuration struct takes a long time to print, and every node is keyed.
	type entry struct {
		tag byte
		key uintptr
		h   uint64
	}
	vals := make([]entry, 0, len(n.Env.Params)+len(n.Env.Vars))
	for sym, v := range n.Env.Params {
		vals = append(vals, entry{'p', uintptr(unsafe.Pointer(sym)), v.Hash()})
	}
	for sym, v := range n.Env.Vars {
		vals = append(vals, entry{'v', uintptr(unsafe.Pointer(sym)), v.Hash()})
	}
	sort.Slice(vals, func(i, j int) bool {
		if vals[i].tag != vals[j].tag {
			return vals[i].tag < vals[j].tag
		}
		return vals[i].key < vals[j].key
	})
	var sb strings.Builder
	fmt.Fprintf(&sb, "%p|", decl)
	for _, v := range vals {
		fmt.Fprintf(&sb, "%c%x=%x,", v.tag, v.key, v.h)
	}
	return sb.String()
}
