package elab

import (
	"cmp"
	"encoding/binary"
	"reflect"
	"slices"
	"strings"
	"unsafe"

	"github.com/jfetkotto/svparse/v2/sema"
)

// SpecializationKey identifies what the node looks like to an analysis that
// binds its body: the declaration it comes from, the values of every
// parameter and genvar in scope, the types its type parameters stand for, and the same of every interface instance
// connected to its interface ports, whose parameters set the widths of what is
// read through them. Two nodes with the same key bind every
// expression to the same types, so an analysis whose result depends on nothing
// else (its findings are reported by source position) need run on one of them.
// The key is built from hashes of the parameter values (sema.Const.Hash), so it
// groups nodes that look alike; share.go compares the inputs exactly before it
// copies a body. A module instantiated fifty times with the same parameters is analysed once.
// "" means the node cannot be keyed and must be analysed.
func (n *Node) SpecializationKey() string {
	if n.keyed {
		return n.key
	}
	return n.computeKey()
}

// computeKey works out SpecializationKey from the node's environment. A node
// copied from a template has it already, worked out once for all the copies
// (see share.go): keying every instance of a design of many tiles took longer
// than building them.
func (n *Node) computeKey() string {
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
	// Most nodes have few values: those stay on the stack.
	var room [32]entry
	vals := room[:0]
	for sym, v := range n.Env.Params {
		vals = append(vals, entry{'p', uintptr(unsafe.Pointer(sym)), v.Hash()})
	}
	own := definitionOf(n.Scope)
	for sym, v := range n.Env.Genvars.All() {
		// An instance carries the genvars of the loops around it, which its
		// own definition cannot name. Keying on them would make every copy
		// of a module in a loop look different.
		if own != nil && definitionOf(sym.Scope) != own {
			continue
		}
		vals = append(vals, entry{'v', uintptr(unsafe.Pointer(sym)), v.Hash()})
	}
	for sym, t := range n.Env.Types {
		vals = append(vals, entry{'t', uintptr(unsafe.Pointer(sym)), sema.Fingerprint(t)})
	}
	slices.SortFunc(vals, func(a, b entry) int {
		if c := cmp.Compare(a.tag, b.tag); c != 0 {
			return c
		}
		return cmp.Compare(a.key, b.key)
	})
	// The key is bytes, not text, built in the one buffer the string keeps
	// (every node is keyed): the declaration's address, then per value its
	// tag and two fixed-width numbers, then per interface port "i", the
	// port's number and the length of the interface's key before the key.
	// Each part starts with its tag and has a known length, so two different
	// environments never write the same bytes.
	var sb strings.Builder
	sb.Grow(8 + len(vals)*17)
	putKey(&sb, uint64(reflect.ValueOf(decl).Pointer()))
	for _, v := range vals {
		sb.WriteByte(v.tag)
		putKey(&sb, uint64(v.key))
		putKey(&sb, v.h)
	}
	// The ports are those of the instance, for a block inside it too.
	inst := n
	for inst.Kind == KindBlock && inst.Parent != nil {
		inst = inst.Parent
	}
	for i := range inst.Ports {
		b := &inst.Ports[i]
		ifc := b.Interface
		if ifc == nil && len(b.Elements) > 0 {
			ifc = b.Elements[0].Interface
		}
		if ifc == nil {
			continue
		}
		sb.WriteByte('i')
		putKey(&sb, uint64(i))
		if !putInterfaceKey(&sb, ifc) {
			return ""
		}
	}
	return sb.String()
}

// putInterfaceKey appends the key of the interface instance ifc and of those
// inside it, which a module reads through its port ("p.i.W") and a defparam can
// set apart (LRM 23.10.1). It reports false if one of them has no key.
func putInterfaceKey(sb *strings.Builder, ifc *Node) bool {
	key := ifc.SpecializationKey()
	if key == "" {
		return false
	}
	putKey(sb, uint64(len(key)))
	sb.WriteString(key)
	nested := nestedIn(ifc)
	putKey(sb, uint64(len(nested)))
	for _, c := range nested {
		if !putInterfaceKey(sb, c) {
			return false
		}
	}
	return true
}

// putKey appends x to a key as eight bytes.
func putKey(sb *strings.Builder, x uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], x)
	sb.Write(b[:])
}

// definitionOf is the definition whose scope holds s, or nil.
func definitionOf(s *sema.Scope) *sema.Definition {
	for ; s != nil; s = s.Parent {
		if s.Def != nil {
			return s.Def
		}
	}
	return nil
}
