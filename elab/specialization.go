package elab

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"reflect"
	"slices"
	"unsafe"

	"github.com/jfetkotto/svparse/v2/sema"
)

// SpecializationKey identifies what the node looks like to an analysis that
// binds its body: the declaration it comes from, the values of every
// parameter and genvar in scope, the types its type parameters stand for, and the same of every interface instance
// connected to its interface ports, whose parameters set the widths of what is
// read through them. For a module declared inside another (LRM 23.4) it holds
// the same of the instance around it, whose names its body can use. Two nodes with the same key bind every
// expression to the same types, so an analysis whose result depends on nothing
// else (its findings are reported by source position) need run on one of them.
// The key is built from hashes of the parameter values (sema.Const.Hash), so it
// groups nodes that look alike; share.go compares the inputs exactly before it
// copies a body. A module instantiated fifty times with the same parameters is analysed once.
// "" means the node cannot be keyed and must be analysed.
//
// An analysis that keys many nodes uses one Keyer for them.
func (n *Node) SpecializationKey() string {
	var k Keyer
	return k.Key(n)
}

// Keyer works out the specialization keys of the nodes of one design (see
// Node.SpecializationKey) and remembers what it worked out for the interface
// instances they are connected to. An interface instance can have interface
// ports of its own (LRM 25.3), so what a module sees through a port is a graph:
// written out in full its size doubles with every level at which one instance
// is reached twice, and walked again for every node it costs the square of the
// length of a chain. So each instance is reduced to a digest of a fixed size,
// once.
//
// The zero value is ready to use. The design must not change while it is in
// use, and it is not safe for several goroutines: each has its own.
type Keyer struct {
	ifaces map[*Node]ifaceDigest
	outers map[*Node]outerDigest
	stack  []*Node // of digest, kept for the next call
	buf    []byte
	worked int // interface instances digested, for the tests
}

// ifaceDigest stands for an interface instance and everything a module can
// read through it.
type ifaceDigest struct {
	state digestState
	sum   [sha256.Size]byte
}

// outerDigest stands for the instance or block around a nested module; ok is
// false if it has no key.
type outerDigest struct {
	ok  bool
	sum [sha256.Size]byte
}

type digestState uint8

const (
	// digestOpen: being worked out. Meeting it again is a cycle.
	digestOpen digestState = iota + 1
	digestDone
	// digestNone: the instance has no key, so neither has a node connected to it.
	digestNone
)

// Key is n.SpecializationKey(). A node copied from a template has it already,
// worked out once for all the copies (see share.go): keying every instance of
// a design of many tiles took longer than building them.
func (k *Keyer) Key(n *Node) string {
	if n.keyed {
		return n.key
	}
	return k.compute(n)
}

// compute works out the key of n from its environment and ports.
func (k *Keyer) compute(n *Node) string {
	for at := n; at != nil; at = outerNode(at) {
		ports := owningInstance(at).Ports
		for i := range ports {
			if ifc := connectedInterface(&ports[i]); ifc != nil && !k.digest(ifc) {
				return ""
			}
		}
	}
	buf, ok := k.appendKey(k.buf[:0], n)
	k.buf = buf
	if !ok {
		return ""
	}
	return string(buf)
}

// connectedInterface is the interface instance a port is connected to, the
// first element's for an array of them, or nil.
func connectedInterface(b *PortBinding) *Node {
	if b.Interface == nil && len(b.Elements) > 0 {
		return b.Elements[0].Interface
	}
	return b.Interface
}

// digest works out the digest of the interface instance root, and first those
// of the instances it is made of. It reports false if root has no key.
//
// It keeps its own stack, since a chain of interface instances can be as long
// as the instance limit and Go cannot recover from a stack overflow. Binding
// the ports rejects a connection that closes a cycle (see ownInstance), so none
// should be met here; if one is, the nodes that lead into it have no key.
func (k *Keyer) digest(root *Node) bool {
	if d, ok := k.ifaces[root]; ok {
		return d.state == digestDone
	}
	if k.ifaces == nil {
		k.ifaces = map[*Node]ifaceDigest{}
	}
	stack := append(k.stack[:0], root)
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		switch k.ifaces[n].state {
		case digestDone, digestNone:
			stack = stack[:len(stack)-1] // met twice before it was worked out
		case digestOpen:
			// Everything it is made of has been worked out.
			stack = stack[:len(stack)-1]
			k.ifaces[n] = k.sum(n)
		default:
			k.ifaces[n] = ifaceDigest{state: digestOpen}
			eachPart(n, func(c *Node) {
				if k.ifaces[c].state == 0 {
					stack = append(stack, c)
				}
			})
		}
	}
	k.stack = stack
	return k.ifaces[root].state == digestDone
}

// eachPart calls f for the nodes whose digests that of n, an interface
// instance or a node inside one, is made of: the interface instances its key
// holds, and those inside it with its generate blocks, which a module reads
// through its port ("p.i.W") and a defparam can set apart (LRM 23.10.1).
func eachPart(n *Node, f func(*Node)) {
	if !n.keyed {
		for at := n; at != nil; at = outerNode(at) {
			ports := owningInstance(at).Ports
			for i := range ports {
				if ifc := connectedInterface(&ports[i]); ifc != nil {
					f(ifc)
				}
			}
		}
	}
	for _, c := range nestedIn(n) {
		f(c)
	}
}

// sum is the digest of n: of its key and the digests of the nodes inside it.
// One of those that is still open is n itself or leads back to it.
func (k *Keyer) sum(n *Node) ifaceDigest {
	k.worked++
	none := ifaceDigest{state: digestNone}
	buf := putKey(k.buf[:0], 0) // the key's length, filled in below
	if n.keyed {
		buf = append(buf, n.key...)
	} else {
		var ok bool
		buf, ok = k.appendKey(buf, n)
		if !ok {
			k.buf = buf
			return none
		}
	}
	size := len(buf) - 8
	binary.LittleEndian.PutUint64(buf, uint64(size))
	for _, c := range nestedIn(n) {
		d := k.ifaces[c]
		if d.state != digestDone {
			k.buf = buf
			return none
		}
		buf = append(buf, d.sum[:]...)
	}
	k.buf = buf
	if size == 0 {
		return none
	}
	return ifaceDigest{state: digestDone, sum: sha256.Sum256(buf)}
}

// appendKey appends the key of n to buf, given the digests of the interface
// instances its ports are connected to. It reports false if n has no key.
func (k *Keyer) appendKey(buf []byte, n *Node) ([]byte, bool) {
	if n.Env == nil {
		return buf, false
	}
	var decl any = n.Decl
	if n.Def != nil {
		decl = n.Def
	}
	if decl == nil {
		return buf, false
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
	for sym, unset := range n.Env.Unset {
		if unset {
			vals = append(vals, entry{'u', uintptr(unsafe.Pointer(sym)), 0}) // not its default
		}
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
		if typeOfABlock(n, sym) {
			continue
		}
		vals = append(vals, entry{'t', uintptr(unsafe.Pointer(sym)), sema.Fingerprint(t)})
	}
	slices.SortFunc(vals, func(a, b entry) int {
		if c := cmp.Compare(a.tag, b.tag); c != 0 {
			return c
		}
		return cmp.Compare(a.key, b.key)
	})
	// The key is bytes, not text: the declaration's address, then per value
	// its tag and two fixed-width numbers, then per interface port "i", the
	// port's number and the digest of the interface instance. Each part starts
	// with its tag and has a known length, so two different environments never
	// write the same bytes.
	buf = putKey(buf, uint64(reflect.ValueOf(decl).Pointer()))
	for _, v := range vals {
		buf = append(buf, v.tag)
		buf = putKey(buf, uint64(v.key))
		buf = putKey(buf, v.h)
	}
	// The ports are those of the instance, for a block inside it too.
	ports := owningInstance(n).Ports
	for i := range ports {
		ifc := connectedInterface(&ports[i])
		if ifc == nil {
			continue
		}
		d := k.ifaces[ifc]
		if d.state != digestDone {
			return buf, false
		}
		buf = append(buf, 'i')
		buf = putKey(buf, uint64(i))
		buf = append(buf, d.sum[:]...)
	}
	if out := outerNode(n); out != nil {
		d := k.outer(out)
		if !d.ok {
			return buf, false
		}
		buf = append(buf, 'o')
		buf = append(buf, d.sum[:]...)
	}
	return buf, true
}

// outer is the digest of n, which is around a nested module, worked out once
// for all the instances in it. The interface instances its ports are connected
// to have theirs already.
func (k *Keyer) outer(n *Node) outerDigest {
	if d, ok := k.outers[n]; ok {
		return d
	}
	var d outerDigest
	if n.keyed {
		d.ok, d.sum = n.key != "", sha256.Sum256([]byte(n.key))
	} else {
		var buf []byte // k.buf holds the key this is a part of
		buf, d.ok = k.appendKey(nil, n)
		d.sum = sha256.Sum256(buf)
	}
	if k.outers == nil {
		k.outers = map[*Node]outerDigest{}
	}
	k.outers[n] = d
	return d
}

// typeOfABlock reports whether sym is a type parameter of a generate block in
// the instance n, whose environment holds it from when the block is built. n's
// own body cannot name it, and it follows from what else the environment has: a
// key made while the body is built, as that of a nested module's instance is,
// must be the one made later.
func typeOfABlock(n *Node, sym *sema.Symbol) bool {
	return n.Kind == KindInstance && sym.Scope != nil && sym.Scope.Kind == sema.ScopeGenerate
}

// putKey appends x to a key as eight bytes.
func putKey(buf []byte, x uint64) []byte {
	return binary.LittleEndian.AppendUint64(buf, x)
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
