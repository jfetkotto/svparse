package sema

import (
	"math/big"
	"sort"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// This file evaluates the built-in array methods of LRM 7.12 in constant
// expressions: the reductions (7.12.3), the locators (7.12.1) and, for a
// constant function, the ordering methods (7.12.2), each with or without a
// "with (expr)" clause (7.12.4).

// evalMethod evaluates an array method that does not change its receiver.
// The methods that change an array run as statements of a constant function
// (see interp.mutate); pop_front and pop_back run there too, wherever they
// appear, through b.effect.
func (b *binder) evalMethod(n *BCall) (Const, bool) {
	if aa, ok := Resolve(n.Recv.Type()).(*AssocArray); ok {
		return b.evalAssocMethod(n, aa)
	}
	if _, _, ok := arrayElemIndex(n.Recv.Type()); !ok {
		return b.notConst("13.4.3", n.src, "a call of %q is not a constant expression", n.Name)
	}
	switch n.Method {
	case "pop_front", "pop_back":
		if call, ok := n.src.(*ast.Call); ok && b.effect != nil {
			return b.effect(call)
		}
		return b.notConst("13.4.3", n.src, "%s changes the array, so it can only run in a constant function", n.Method)
	case "delete", "push_back", "push_front", "insert", "sort", "rsort", "reverse", "shuffle":
		return b.notConst("13.4.3", n.src, "%s returns no value: in a constant function, use it as a statement", n.Method)
	case "size", "num":
		if len(n.Args) != 0 {
			return b.notConst("13.4.3", n.src, "%s takes no arguments", n.Method)
		}
		v, ok := b.eval(n.Recv)
		if !ok {
			return Const{}, false
		}
		if v.Kind != ConstArray {
			return b.notConst("13.4.3", n.src, "the array has no constant value")
		}
		return intConst(svint.FromInt64(32, int64(v.Len())).AsSigned()), true
	}
	return b.evalArrayMethod(n)
}

// arrayItems lists the elements of an array value with the index of each:
// a fixed-size array's from its left bound, a dynamic array's or queue's from
// 0, an associative array's keys in order. A compact array is written out
// (see Const.Elems), so callers limit its Len first (maxConstDense).
func arrayItems(t Type, v Const) (elems, index []Const, ok bool) {
	switch t := Resolve(t).(type) {
	case *UnpackedArray:
		if v.Kind != ConstArray {
			return nil, nil, false
		}
		for i, k := range rangeIndices(t.Range) {
			if i >= v.Len() {
				break
			}
			index = append(index, intConst(svint.FromInt64(32, k).AsSigned()))
		}
		return v.dense()[:len(index)], index, true
	case *DynamicArray, *Queue:
		if v.Kind != ConstArray {
			return nil, nil, false
		}
		for i := range v.Len() {
			index = append(index, intConst(svint.FromInt64(32, int64(i)).AsSigned()))
		}
		return v.dense(), index, true
	case *AssocArray:
		if v.Kind != ConstAssoc {
			return nil, nil, false
		}
		return v.Elems, v.Keys, true
	}
	return nil, nil, false
}

// withValues gives, for each element, the value of the call's with clause
// with the iterator set to it, or the element itself when there is no clause.
func (b *binder) withValues(n *BCall, elems, index []Const) ([]Const, bool) {
	if n.With == nil {
		return elems, true
	}
	// The iterator's values go in a copy of the variables: the map given may
	// be shared with other environments (an elaborated generate block shares
	// its parent's), and is never written.
	env := b.environment()
	saved := env.Vars
	vars := make(map[*Symbol]Const, len(saved)+2)
	for k, v := range saved {
		vars[k] = v
	}
	env.Vars = vars
	defer func() { env.Vars = saved }()
	out := make([]Const, len(elems))
	defer b.fill(&out)()
	for i, e := range elems {
		env.Vars[n.Iter] = e
		env.Vars[n.IterIndex] = index[i]
		v, ok := b.eval(n.With)
		if !ok {
			return nil, false
		}
		out[i] = v
	}
	return out, true
}

// constCmp orders two values of one kind: numbers by value, strings
// lexicographically. ok is false for values that cannot be ordered (an x or
// z bit, an aggregate).
func constCmp(a, c Const) (int, bool) {
	switch {
	case a.Kind == ConstString && c.Kind == ConstString:
		return strings.Compare(a.Str, c.Str), true
	case a.Kind == ConstReal || c.Kind == ConstReal:
		x, y := asReal(a), asReal(c)
		switch {
		case x < y:
			return -1, true
		case x > y:
			return 1, true
		}
		return 0, true
	case a.Kind == ConstInt && c.Kind == ConstInt:
		x, ok1 := a.Int.Big()
		y, ok2 := c.Int.Big()
		if !ok1 || !ok2 {
			return 0, false
		}
		return x.Cmp(y), true
	}
	return 0, false
}

func asReal(c Const) float64 {
	if c.Kind == ConstReal {
		return c.Real
	}
	if x, ok := c.Int.Big(); ok {
		f, _ := new(big.Float).SetInt(x).Float64()
		return f
	}
	return 0
}

// constSame reports whether two values are equal, for unique (LRM 7.12.1).
func constSame(a, c Const) bool {
	if a.Kind == ConstObject || c.Kind == ConstObject || a.Kind == ConstNull || c.Kind == ConstNull {
		return a.Kind == c.Kind && a.obj == c.obj
	}
	if a.Kind == ConstArray || a.Kind == ConstAssoc || c.Kind == ConstArray || c.Kind == ConstAssoc {
		if a.Kind != c.Kind || a.Len() != c.Len() || len(a.Keys) != len(c.Keys) {
			return false
		}
		for i := range a.Keys {
			if !constSame(a.Keys[i], c.Keys[i]) {
				return false
			}
		}
		same := true
		eachPair(a, c, func(_ int, x, y Const) bool {
			same = constSame(x, y)
			return same
		})
		return same
	}
	if a.Kind == ConstInt && c.Kind == ConstInt {
		return svint.Truth(svint.CaseEq(a.Int, c.Int)) == svint.Bit1
	}
	r, ok := constCmp(a, c)
	return ok && r == 0
}

// evalArrayMethod evaluates the reductions and locators.
func (b *binder) evalArrayMethod(n *BCall) (Const, bool) {
	elem, _, _ := arrayElemIndex(n.Recv.Type())
	needsWith := strings.HasPrefix(n.Method, "find")
	switch {
	case needsWith && n.With == nil:
		return b.notConst("7.12.1", n.src, "%s needs a with clause", n.Method)
	case n.Method == "shuffle":
		return b.notConst("7.12", n.src, "shuffle is random, so it is not constant")
	}
	if n.With == nil && len(n.Args) != 0 {
		return b.notConst("7.12", n.src, "%s takes no arguments here", n.Method)
	}
	v, ok := b.eval(n.Recv)
	if !ok {
		return Const{}, false
	}
	if v.Len() > maxConstDense {
		return b.denseLimitAt(n.src, n.Recv.Type())
	}
	elems, index, ok := arrayItems(n.Recv.Type(), v)
	if !ok {
		return b.notConst("7.12", n.src, "the array has no constant value")
	}
	b.environment().steps += len(elems)
	vals, ok := b.withValues(n, elems, index)
	if !ok {
		return Const{}, false
	}
	switch n.Method {
	case "min", "max", "unique", "unique_index":
		if work := orderWork(vals); work > 0 && !b.spend(n.src, work) {
			return Const{}, false
		}
	}
	queue := func(items []Const) (Const, bool) {
		return Const{Kind: ConstArray, Elems: items}, true
	}
	pick := func(want func(i int) bool, first, last bool) []Const {
		var out []int
		for i := range vals {
			if want(i) {
				out = append(out, i)
			}
		}
		switch {
		case len(out) == 0:
		case first:
			out = out[:1]
		case last:
			out = out[len(out)-1:]
		}
		res := make([]Const, len(out))
		for k, i := range out {
			if strings.HasSuffix(n.Method, "index") {
				res[k] = index[i]
			} else {
				res[k] = elems[i]
			}
		}
		return res
	}
	truthOf := func(i int) bool { return svint.Truth(truth(vals[i])) == svint.Bit1 }

	switch n.Method {
	case "sum", "product", "and", "or", "xor":
		rt := elem
		if n.With != nil {
			rt = n.With.Type()
		}
		if !IsIntegral(rt) {
			return b.notConst("7.12", n.src, "%s needs integral values", n.Method)
		}
		op := map[string]func(x, y svint.Value) svint.Value{"sum": svint.Add, "product": svint.Mul, "and": svint.And, "or": svint.Or, "xor": svint.Xor}[n.Method]
		var acc Const
		switch n.Method {
		case "product":
			acc = b.conv(intConst(svint.FromInt64(32, 1)), rt)
		case "and":
			acc = b.conv(intConst(svint.FromInt64(32, -1)), rt)
		default:
			acc = b.conv(intConst(svint.FromInt64(32, 0)), rt)
		}
		for _, e := range vals {
			if e.Kind != ConstInt {
				return b.notConst("7.12", n.src, "%s needs integral values", n.Method)
			}
			acc = b.conv(intConst(op(acc.Int, e.Int)), rt)
		}
		return acc, true
	case "find", "find_index":
		return queue(pick(truthOf, false, false))
	case "find_first", "find_first_index":
		return queue(pick(truthOf, true, false))
	case "find_last", "find_last_index":
		return queue(pick(truthOf, false, true))
	case "min", "max":
		best := -1
		for i := range vals {
			if best < 0 {
				best = i
				continue
			}
			c, ok := constCmp(vals[i], vals[best])
			if !ok {
				return b.notConst("7.12", n.src, "%s needs values that can be ordered", n.Method)
			}
			if (n.Method == "min" && c < 0) || (n.Method == "max" && c > 0) {
				best = i
			}
		}
		return queue(pick(func(i int) bool { return i == best }, false, false))
	case "unique", "unique_index":
		var seen []Const
		return queue(pick(func(i int) bool {
			for _, s := range seen {
				if constSame(s, vals[i]) {
					return false
				}
			}
			seen = append(seen, vals[i])
			return true
		}, false, false))
	}
	return b.notConst("7.12", n.src, "the array method %s is not supported in a constant expression", n.Method)
}

// orderArray runs sort, rsort or reverse on an array value (LRM 7.12.2):
// sort and rsort are stable and order by the with clause when there is one.
func (b *binder) orderArray(n *BCall, t Type, v Const) (Const, bool) {
	if n.Method == "shuffle" {
		return b.notConst("7.12.2", n.src, "shuffle is random, so it is not constant")
	}
	if _, isAssoc := Resolve(t).(*AssocArray); isAssoc {
		return b.notConst("7.12.2", n.src, "an associative array cannot be %sed", strings.TrimSuffix(n.Method, "e"))
	}
	if v.Len() > maxConstDense {
		return b.denseLimitAt(n.src, t)
	}
	elems, index, ok := arrayItems(t, v)
	if !ok {
		return b.notConst("7.12.2", n.src, "the array has no constant value")
	}
	out := append([]Const(nil), elems...)
	if n.Method == "reverse" {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
		return Const{Kind: ConstArray, Elems: out}, true
	}
	keys, ok := b.withValues(n, elems, index)
	if !ok {
		return Const{}, false
	}
	b.environment().steps += len(out)
	if work := orderWork(keys); work > 0 && !b.spend(n.src, work) {
		return Const{}, false
	}
	order := make([]int, len(out))
	for i := range order {
		order[i] = i
	}
	bad := false
	sort.SliceStable(order, func(i, j int) bool {
		c, ok := constCmp(keys[order[i]], keys[order[j]])
		if !ok {
			bad = true
		}
		if n.Method == "rsort" {
			return c > 0
		}
		return c < 0
	})
	if bad {
		return b.notConst("7.12.2", n.src, "%s needs values that can be ordered", n.Method)
	}
	sorted := make([]Const, len(out))
	for i, k := range order {
		sorted[i] = out[k]
	}
	return Const{Kind: ConstArray, Elems: sorted}, true
}
