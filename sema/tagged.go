package sema

import (
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// This file holds tagged union values (LRM 7.3.2) for constant evaluation:
// a ConstArray of two elements, the tag (the member's index, as an int) and
// the member's value (ConstNull for a void member).

func taggedValue(member int, v Const) Const {
	return Const{Kind: ConstArray, Elems: []Const{intConst(svint.FromInt64(32, int64(member)).AsSigned()), v}}
}

// taggedTag gives a tagged union value's tag.
func taggedTag(c Const) (int, bool) {
	if c.Kind != ConstArray || len(c.Elems) != 2 {
		return 0, false
	}
	n, ok := c.Elems[0].Int64()
	return int(n), ok
}

// defaultTagged is the value of a tagged union that has not been assigned:
// LRM 7.3.2 leaves its tag undefined; here it is the first member, holding
// its default.
func defaultTagged(u *Union, budget, depth int) (Const, int, bool) {
	if len(u.Members) == 0 {
		return Const{}, 0, false
	}
	if u.Members[0].Type == Void {
		return taggedValue(0, Const{Kind: ConstNull}), 1, true
	}
	v, n, ok := defaultLeaves(u.Members[0].Type, budget, depth+1)
	if !ok {
		return Const{}, 0, false
	}
	return taggedValue(0, v), n + 1, true
}

func (b *binder) evalTagged(n *BTagged) (Const, bool) {
	v := Const{Kind: ConstNull}
	if n.X != nil {
		var ok bool
		if v, ok = b.evalText(n.X); !ok {
			return Const{}, false
		}
		if u, isUnion := Resolve(n.typ).(*Union); isUnion && n.Member < len(u.Members) {
			v = b.conv(v, u.Members[n.Member].Type)
		}
	}
	return taggedValue(n.Member, v), true
}

// taggedMember reads a member of a tagged union, which is an error unless the
// union holds that member (LRM 7.3.2).
func (b *binder) taggedMember(n *BMember, u *Union, x Const) (Const, bool) {
	tag, ok := taggedTag(x)
	if !ok {
		return b.notConst("7.3.2", n.src, "the tagged union has no constant value")
	}
	for i, m := range u.Members {
		if !ident.Same(m.Name, n.Field) {
			continue
		}
		if i != tag {
			held := "?"
			if tag >= 0 && tag < len(u.Members) {
				held = u.Members[tag].Name
			}
			return b.notConst("7.3.2", n.src, "the union holds member %s, not %s", held, m.Name)
		}
		if m.Type == Void {
			return b.notConst("7.3.2", n.src, "member %s is void and has no value", m.Name)
		}
		return x.Elems[1], true
	}
	return b.notConst("7.3.2", n.src, "no member %q in this constant", n.Field)
}
