package preprocessor

import "slices"

// macroTable is the set of definitions in force, as an immutable AVL tree
// ordered by name; nil is the empty set. set and delete return a new root that
// shares every subtree they did not change, so handing a table to another file
// copies nothing, and a file that defines n macros costs O(n log size).
type macroTable struct {
	name        string
	def         *macroDef
	left, right *macroTable
	height      int
}

func (t *macroTable) get(name string) (*macroDef, bool) {
	for t != nil {
		switch {
		case name < t.name:
			t = t.left
		case name > t.name:
			t = t.right
		default:
			return t.def, true
		}
	}
	return nil, false
}

func (t *macroTable) size() int {
	if t == nil {
		return 0
	}
	return t.height
}

func node(left *macroTable, name string, def *macroDef, right *macroTable) *macroTable {
	return &macroTable{name: name, def: def, left: left, right: right, height: 1 + max(left.size(), right.size())}
}

// balance is node for subtrees whose heights may differ by two.
func balance(left *macroTable, name string, def *macroDef, right *macroTable) *macroTable {
	switch {
	case left.size() > right.size()+1:
		if left.left.size() >= left.right.size() {
			return node(left.left, left.name, left.def, node(left.right, name, def, right))
		}
		m := left.right
		return node(node(left.left, left.name, left.def, m.left), m.name, m.def, node(m.right, name, def, right))
	case right.size() > left.size()+1:
		if right.right.size() >= right.left.size() {
			return node(node(left, name, def, right.left), right.name, right.def, right.right)
		}
		m := right.left
		return node(node(left, name, def, m.left), m.name, m.def, node(m.right, right.name, right.def, right.right))
	}
	return node(left, name, def, right)
}

// set is the table with name defined as def. Defining it again exactly as it
// was returns t itself, so that the table counts as unchanged.
func (t *macroTable) set(name string, def *macroDef) *macroTable {
	if t == nil {
		return node(nil, name, def, nil)
	}
	switch {
	case name < t.name:
		if l := t.left.set(name, def); l != t.left {
			return balance(l, t.name, t.def, t.right)
		}
	case name > t.name:
		if r := t.right.set(name, def); r != t.right {
			return balance(t.left, t.name, t.def, r)
		}
	case !t.def.same(def):
		return node(t.left, name, def, t.right)
	}
	return t
}

// delete is the table without name: t itself if it was not there.
func (t *macroTable) delete(name string) *macroTable {
	if t == nil {
		return nil
	}
	switch {
	case name < t.name:
		if l := t.left.delete(name); l != t.left {
			return balance(l, t.name, t.def, t.right)
		}
		return t
	case name > t.name:
		if r := t.right.delete(name); r != t.right {
			return balance(t.left, t.name, t.def, r)
		}
		return t
	}
	if t.left == nil {
		return t.right
	}
	if t.right == nil {
		return t.left
	}
	next := t.right
	for next.left != nil {
		next = next.left
	}
	return balance(t.left, next.name, next.def, t.right.delete(next.name))
}

func (t *macroTable) each(f func(name string, def *macroDef)) {
	if t != nil {
		t.left.each(f)
		f(t.name, t.def)
		t.right.each(f)
	}
}

// same reports whether two definitions expand alike, token for token and
// position for position: expansions carry the positions of the body.
func (d *macroDef) same(o *macroDef) bool {
	if d == o {
		return true
	}
	return d.name == o.name && d.isFunctionLike == o.isFunctionLike && d.defFile == o.defFile &&
		slices.Equal(d.body, o.body) &&
		slices.EqualFunc(d.params, o.params, func(a, b macroParam) bool {
			return a.name == b.name && a.hasDefault == b.hasDefault && slices.Equal(a.defaultToks, b.defaultToks)
		})
}

func (m *Macros) table() *macroTable {
	if m == nil {
		return nil
	}
	return m.root
}

// Changed lists, in order, the names that old and m do not define alike:
// those only one of them defines, and those defined differently. A nil set is
// empty. A different `default_nettype is listed as "`default_nettype", and a
// different `unconnected_drive as "`unconnected_drive". It costs about the
// size of the difference when one set was made from the other, or both from a
// third.
func (m *Macros) Changed(old *Macros) []string {
	out := m.changedDefinitions(old)
	if m.setting() != old.setting() {
		i, _ := slices.BinarySearch(out, nettypeName)
		out = slices.Insert(out, i, nettypeName)
	}
	if m.driveSetting() != old.driveSetting() {
		i, _ := slices.BinarySearch(out, driveName)
		out = slices.Insert(out, i, driveName)
	}
	return out
}

// changedDefinitions is Changed of the macro definitions alone.
func (m *Macros) changedDefinitions(old *Macros) []string {
	// A walk of each tree in name order, as a stack of whole subtrees still to
	// be visited and single entries, skipping the subtrees the two share.
	type item struct {
		t     *macroTable
		whole bool
	}
	push := func(s []item, t *macroTable) []item {
		if t != nil {
			s = append(s, item{t, true})
		}
		return s
	}
	open := func(s []item) []item {
		t := s[len(s)-1].t
		s = push(s[:len(s)-1], t.right)
		s = append(s, item{t, false})
		return push(s, t.left)
	}
	a, b := push(nil, m.table()), push(nil, old.table())
	var out []string
	for len(a) > 0 && len(b) > 0 {
		x, y := a[len(a)-1], b[len(b)-1]
		switch {
		case x.whole && y.whole && x.t == y.t:
			a, b = a[:len(a)-1], b[:len(b)-1]
		case x.whole && (!y.whole || x.t.height >= y.t.height):
			a = open(a)
		case y.whole:
			b = open(b)
		case x.t.name < y.t.name:
			out = append(out, x.t.name)
			a = a[:len(a)-1]
		case x.t.name > y.t.name:
			out = append(out, y.t.name)
			b = b[:len(b)-1]
		default:
			if !x.t.def.same(y.t.def) {
				out = append(out, x.t.name)
			}
			a, b = a[:len(a)-1], b[:len(b)-1]
		}
	}
	for _, rest := range [][]item{a, b} {
		for i := len(rest) - 1; i >= 0; i-- {
			if it := rest[i]; it.whole {
				it.t.each(func(name string, _ *macroDef) { out = append(out, name) })
			} else {
				out = append(out, it.t.name)
			}
		}
	}
	return out
}

// WithoutFile is the set without the definitions written in file, or m itself
// if it has none. A header that is also read on its own, after a file that
// included it, starts from this: otherwise its own include guard would leave
// it empty.
func (m *Macros) WithoutFile(file string) *Macros {
	if m == nil {
		return nil
	}
	root := m.root
	m.root.each(func(name string, def *macroDef) {
		if def.defFile == file {
			root = root.delete(name)
		}
	})
	if root == m.root {
		return m
	}
	return &Macros{root: root, nettype: m.nettype, drive: m.drive}
}

// Update is the set m with each of names defined as it is in from, or not
// defined where from does not. It costs the number of names, not the size of
// either set, and the result shares the rest with m.
func (m *Macros) Update(from *Macros, names []string) *Macros {
	root := m.table()
	nettype, drive := m.setting(), m.driveSetting()
	for _, name := range names {
		if name == nettypeName {
			nettype = from.setting()
		} else if name == driveName {
			drive = from.driveSetting()
		} else if def, ok := from.table().get(name); ok {
			root = root.set(name, def)
		} else {
			root = root.delete(name)
		}
	}
	if m != nil && root == m.root && nettype == m.nettype && drive == m.drive {
		return m
	}
	return &Macros{root: root, nettype: nettype, drive: drive}
}

// Differ is Changed restricted to names: those of them that m and old do not
// define alike, in the order given.
func (m *Macros) Differ(old *Macros, names []string) []string {
	var out []string
	for _, name := range names {
		if name == nettypeName {
			if m.setting() != old.setting() {
				out = append(out, name)
			}
			continue
		}
		if name == driveName {
			if m.driveSetting() != old.driveSetting() {
				out = append(out, name)
			}
			continue
		}
		a, inA := m.table().get(name)
		b, inB := old.table().get(name)
		if inA != inB || inA && !a.same(b) {
			out = append(out, name)
		}
	}
	return out
}
