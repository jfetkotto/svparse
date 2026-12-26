package sema

import (
	"sort"
	"strings"
)

// This file holds associative array values (LRM 7.8, 7.9) for constant
// evaluation: a ConstAssoc keeps its keys sorted in index order, so lookup is
// a binary search and first, next, foreach and the rest walk them in order.

// assocKey converts a key to the array's index type (none for "[*]") and
// reports whether it is a usable key: a key with an x or z bit is not (LRM
// 7.8.6).
func (b *binder) assocKey(k Const, aa *AssocArray) (Const, bool) {
	if aa.Index != nil {
		k = b.conv(k, aa.Index)
	}
	switch k.Kind {
	case ConstString:
		return k, true
	case ConstInt:
		return k, k.Int.IsKnown()
	}
	return k, false
}

// evalKey evaluates a key of an array of type aa, to be given to assocKey.
func (b *binder) evalKey(k BoundExpr, aa *AssocArray) (Const, bool) {
	if aa.Index == nil {
		return b.eval(k)
	}
	return b.evalText(k)
}

// assocCmp orders two keys of one array: strings lexicographically,
// integral keys by value (LRM 7.9.4).
func assocCmp(a, c Const) int {
	if a.Kind == ConstString || c.Kind == ConstString {
		return strings.Compare(a.Str, c.Str)
	}
	x, ok1 := a.Int.Big()
	y, ok2 := c.Int.Big()
	if !ok1 || !ok2 {
		return 0
	}
	return x.Cmp(y)
}

// assocFind is the position of key k in m, or where it would go.
func assocFind(m Const, k Const) (int, bool) {
	i := sort.Search(len(m.Keys), func(i int) bool { return assocCmp(m.Keys[i], k) >= 0 })
	return i, i < len(m.Keys) && assocCmp(m.Keys[i], k) == 0
}

// assocInsert returns m with key k set to v, as a new value.
func assocInsert(m Const, k, v Const) Const {
	i, found := assocFind(m, k)
	if found {
		elems := append([]Const(nil), m.Elems...)
		elems[i] = v
		return Const{Kind: ConstAssoc, Keys: m.Keys, Elems: elems}
	}
	keys := make([]Const, 0, len(m.Keys)+1)
	keys = append(append(append(keys, m.Keys[:i]...), k), m.Keys[i:]...)
	elems := make([]Const, 0, len(m.Elems)+1)
	elems = append(append(append(elems, m.Elems[:i]...), v), m.Elems[i:]...)
	return Const{Kind: ConstAssoc, Keys: keys, Elems: elems}
}

// assocDelete returns m without key k.
func assocDelete(m Const, k Const) Const {
	i, found := assocFind(m, k)
	if !found {
		return m
	}
	keys := append(append([]Const(nil), m.Keys[:i]...), m.Keys[i+1:]...)
	elems := append(append([]Const(nil), m.Elems[:i]...), m.Elems[i+1:]...)
	return Const{Kind: ConstAssoc, Keys: keys, Elems: elems}
}

// assocElement reads m[k]; a key that is not there reads the element type's
// default (LRM 7.8.6).
func (b *binder) assocElement(n *BIndex, m Const) (Const, bool) {
	aa, ok := Resolve(n.X.Type()).(*AssocArray)
	if !ok {
		return b.notConst("7.8", n.src, "cannot index this value in a constant expression")
	}
	k, ok := b.evalKey(n.Index, aa)
	if !ok {
		return Const{}, false
	}
	d, held := defaultValue(aa.Elem)
	key, valid := b.assocKey(k, aa)
	if valid {
		if i, found := assocFind(m, key); found {
			return m.Elems[i], true
		}
	}
	if !held {
		return b.notConst("7.8", n.src, "%s cannot be held in a constant expression", aa.Elem)
	}
	return d, true
}

// convAssoc converts every key and element to aa's types, keeping the keys
// sorted (a later duplicate wins).
func (b *binder) convAssoc(c Const, aa *AssocArray, depth int) Const {
	out := Const{Kind: ConstAssoc}
	b.environment().steps += len(c.Elems) / 16
	for i := range c.Keys {
		k, ok := b.assocKey(c.Keys[i], aa)
		if !ok {
			continue
		}
		v := c.Elems[i]
		if v.Kind == ConstArray || v.Kind == ConstAssoc || isUnpackedAggregate(aa.Elem) {
			v = b.convAggregate(v, aa.Elem, depth+1)
		} else {
			v = b.conv(v, aa.Elem)
		}
		out = assocInsert(out, k, v)
	}
	return out
}

// evalAssocPattern builds an associative array from "'{k: v, ...}" (LRM
// 10.9.2).
func (b *binder) evalAssocPattern(n *BAssignPattern, aa *AssocArray) (Const, bool) {
	out := Const{Kind: ConstAssoc}
	defer b.fill(&out.Elems)()
	for i, item := range n.Items {
		kc, ok := b.evalKey(n.Keys[i], aa)
		if !ok {
			return Const{}, false
		}
		k, valid := b.assocKey(kc, aa)
		if !valid {
			return b.notConst("10.9.2", n.Keys[i].Source(), "the key is not a known value")
		}
		v, ok := b.evalText(item)
		if !ok {
			return Const{}, false
		}
		out = assocInsert(out, k, b.conv(v, n.ElemTypes[i]))
	}
	return out, true
}
