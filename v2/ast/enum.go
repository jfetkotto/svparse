package ast

import (
	"strconv"
	"strings"
)

// maxEnumRange bounds how many names one "name[N]" may declare, so that a
// mistyped number cannot exhaust memory.
const maxEnumRange = 1 << 16

// Names are the enumeration constants the member declares: Name itself, or,
// with a range, "name[3]" giving name0 to name2 and "name[5:7]" giving name5
// to name7 in the order written (LRM 6.19.2). It is Name alone if the range
// is not made of plain numbers.
func (m *EnumMember) Names() []string {
	first, last, ok := m.rangeBounds()
	if !ok {
		return []string{m.Name}
	}
	step := 1
	if last < first {
		step = -1
	}
	out := make([]string, 0, step*(last-first)+1)
	for i := first; ; i += step {
		out = append(out, m.Name+strconv.Itoa(i))
		if i == last {
			return out
		}
	}
}

func (m *EnumMember) rangeBounds() (first, last int, ok bool) {
	if m.Range == nil {
		return 0, 0, false
	}
	first, ok = rangeNumber(m.Range.LeftExpr)
	if !ok {
		return 0, 0, false
	}
	if m.Range.RightExpr == nil {
		return 0, first - 1, first > 0 && first <= maxEnumRange
	}
	last, ok = rangeNumber(m.Range.RightExpr)
	return first, last, ok && max(first, last)-min(first, last) < maxEnumRange
}

// rangeNumber is the value of an integer literal, sized or not (LRM A.2.2.1
// allows only a number here).
func rangeNumber(e Expr) (int, bool) {
	lit, ok := e.(*Literal)
	if !ok || lit.Kind != LitInt {
		return 0, false
	}
	text := strings.ToLower(strings.NewReplacer("_", "", " ", "").Replace(lit.Text))
	base := 10
	if _, digits, based := strings.Cut(text, "'"); based {
		digits = strings.TrimPrefix(digits, "s")
		if digits == "" {
			return 0, false
		}
		base = map[byte]int{'b': 2, 'o': 8, 'd': 10, 'h': 16}[digits[0]]
		text = digits[1:]
	}
	n, err := strconv.ParseInt(text, base, 32)
	return int(n), err == nil && n >= 0
}
