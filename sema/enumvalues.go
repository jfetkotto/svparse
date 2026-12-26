package sema

import (
	"fmt"
	"math/big"

	"github.com/jfetkotto/svparse/v2/svint"
)

// enumValues is the values that the members of one enum have so far, in the bits
// of its base type (LRM 6.19: they "shall be unique").
//
// Only the low 64 bits of a value are kept with it. The bits above them are kept
// once in tops, so that many members of a very wide enum cost no more than those
// of any other.
type enumValues struct {
	width  int
	signed bool
	seen   map[enumInt]string
	tops   []svint.Value
	byHash map[uint64][]int // indexes of tops, by Value.Hash
}

// enumInt is a value of an enum. If it has no x or z bit, word is its low 64 bits
// and top, in a base of more than that, the index of the others in tops.
// Otherwise the whole value is in tops.
type enumInt struct {
	word    uint64
	top     int
	unknown bool
	// past is set on what an increment of the greatest value gives, which it
	// is an error to need (LRM 6.19).
	past bool
}

func newEnumValues(width int, signed bool) *enumValues {
	return &enumValues{width: width, signed: signed, seen: map[enumInt]string{}}
}

// of is v, a value of the base type.
func (s *enumValues) of(v svint.Value) enumInt {
	switch {
	case !v.IsKnown():
		return enumInt{top: s.keepTop(v), unknown: true}
	case s.width <= 64:
		n, _ := v.AsUnsigned().Uint64()
		return enumInt{word: n}
	}
	low, _ := v.Resize(64).AsUnsigned().Uint64()
	return enumInt{word: low, top: s.keepTop(svint.Shr(v.AsUnsigned(), svint.FromUint64(32, 64)).Resize(s.width - 64))}
}

func (s *enumValues) keepTop(v svint.Value) int {
	h := v.Hash()
	for _, i := range s.byHash[h] {
		if svint.Identical(s.tops[i], v) {
			return i
		}
	}
	if s.byHash == nil {
		s.byHash = map[uint64][]int{}
	}
	s.tops = append(s.tops, v)
	s.byHash[h] = append(s.byHash[h], len(s.tops)-1)
	return len(s.tops) - 1
}

// max is the greatest value of the base type.
func (s *enumValues) max() svint.Value { return greatest(s.width, s.signed) }

func greatest(width int, signed bool) svint.Value {
	v := svint.Fill(svint.Bit1, width, false)
	if signed {
		v = svint.Shr(v, svint.FromUint64(32, 1))
	}
	return withSign(v, signed)
}

// after is one more than n, a value with no x or z bits.
func (s *enumValues) after(n enumInt) enumInt {
	if s.width <= 64 {
		mask := ^uint64(0) >> (64 - s.width)
		most := mask
		if s.signed {
			most >>= 1
		}
		return enumInt{word: (n.word + 1) & mask, past: n.word == most}
	}
	if n.word != ^uint64(0) {
		return enumInt{word: n.word + 1, top: n.top}
	}
	top := s.tops[n.top]
	return enumInt{
		top:  s.keepTop(svint.Add(top, svint.FromUint64(top.Width(), 1))),
		past: svint.Identical(top, greatest(top.Width(), s.signed).AsUnsigned()),
	}
}

// add notes that name has the value n, and returns the last member that has it
// already, if one does.
func (s *enumValues) add(n enumInt, name string) (other string, dup bool) {
	other, dup = s.seen[n]
	s.seen[n] = name
	return other, dup
}

// longestDecimal is the widest base whose values a message gives in decimal,
// which takes time that grows with the square of the width.
const longestDecimal = 128

// text is n for a message.
func (s *enumValues) text(n enumInt) string {
	var v svint.Value
	switch {
	case n.unknown:
		return s.tops[n.top].String()
	case s.width <= 64:
		v = svint.FromUint64(s.width, n.word)
	default:
		v = svint.Concat(s.tops[n.top], svint.FromUint64(64, n.word))
	}
	if v = withSign(v, s.signed); s.width <= longestDecimal {
		return v.Decimal()
	}
	return v.String()
}

// pastProblem is the message for name, which takes the value after the greatest.
func (s *enumValues) pastProblem(name string) string {
	if s.width > longestDecimal {
		return fmt.Sprintf("enum member %q follows the greatest value of the base type, which holds %s", name, s.limits())
	}
	n, _ := s.max().Big()
	return fmt.Sprintf("the value %s of enum member %q does not fit the base type, which holds %s", n.Add(n, big.NewInt(1)), name, s.limits())
}

// limits is the least and greatest values of the base type, for a message.
func (s *enumValues) limits() string {
	if s.width > longestDecimal {
		return fmt.Sprintf("%d bits", s.width)
	}
	least := "0"
	if s.signed {
		n, _ := s.max().Big()
		least = n.Not(n).String()
	}
	return least + " to " + s.max().Decimal()
}
