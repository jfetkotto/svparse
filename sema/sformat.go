package sema

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/svint"
)

// formatConst renders a $sformatf format string with constant arguments (LRM
// 21.2.1, 21.3.3). LRM 11.2.1 does not list $sformatf among the constant
// system functions, but slang, Questa and VCS evaluate it in a constant
// expression, as in "LoggerName($sformatf("m_%0d", i))", and so does this.
// Only the specifiers whose text depends on the values alone are taken: %d,
// %h/%x, %o, %b, %s, %c, %e, %f, %g and %%, with a field width ("%0d", "%8h").
// The others (%t, %m, %v, %u, %z, %p, %l) need a simulation, and fail.
//
// room is the most characters the text may have. Once it is longer it is left
// there, and what is returned only says so by its length. work is the bits
// written as digits, which take longer than text does.
func formatConst(format string, args []Const, room int) (text string, work int, ok bool) {
	var out strings.Builder
	next := 0
	arg := func() (Const, bool) {
		if next >= len(args) {
			return Const{}, false
		}
		next++
		return args[next-1], true
	}
	for i := 0; i < len(format); i++ {
		if out.Len() > room {
			return out.String(), work, true
		}
		c := format[i]
		if c != '%' {
			out.WriteByte(c)
			continue
		}
		i++
		if i >= len(format) {
			return "", 0, false
		}
		if format[i] == '%' {
			out.WriteByte('%')
			continue
		}
		left := false
		if format[i] == '-' {
			left = true
			i++
		}
		start := i
		for i < len(format) && (format[i] >= '0' && format[i] <= '9' || format[i] == '.') {
			i++
		}
		if i >= len(format) {
			return "", 0, false
		}
		spec := format[start:i]
		width, prec := -1, -1
		if w, p, dot := strings.Cut(spec, "."); spec != "" {
			if w != "" {
				n, err := strconv.Atoi(w)
				if err != nil || n > 1024 {
					return "", 0, false
				}
				width = n
			}
			if dot {
				n, err := strconv.Atoi(p)
				if err != nil || n > 64 {
					return "", 0, false
				}
				prec = n
			}
		}
		v, ok := arg()
		if !ok {
			return "", 0, false
		}
		if verb := format[i] | 0x20; verb != 's' && verb != 'c' {
			work += v.Int.Width() + 8*len(v.Str)
		}
		text, ok := formatOne(format[i]|0x20, v, width, prec)
		if !ok {
			return "", 0, false
		}
		if pad := width - len(text); pad > 0 {
			if left {
				text += strings.Repeat(" ", pad)
			} else {
				text = strings.Repeat(" ", pad) + text
			}
		}
		out.WriteString(text)
	}
	return out.String(), work, next == len(args)
}

// formatOne renders one argument by the specifier verb (lower case). With no
// field width, an integer fills the width its type needs: %d with spaces, the
// other radixes with zeros (LRM 21.2.1.3); a width of 0 takes no more than the
// digits themselves.
func formatOne(verb byte, v Const, width, prec int) (string, bool) {
	switch verb {
	case 'e', 'f', 'g':
		var f float64
		switch v.Kind {
		case ConstReal:
			f = v.Real
		case ConstInt:
			n, ok := v.Int.Big()
			if !ok || !v.numeral() {
				return "", false
			}
			f, _ = new(big.Float).SetInt(n).Float64()
		default:
			return "", false
		}
		if prec < 0 {
			prec = 6
		}
		if math.IsInf(f, 0) || math.IsNaN(f) {
			return strconv.FormatFloat(f, 'g', -1, 64), true
		}
		return strconv.FormatFloat(f, verb, prec, 64), true
	case 's':
		switch v.Kind {
		case ConstString:
			return stringOf(v), true
		case ConstInt:
			if v.wide != 0 && v.wide <= maxConstText && v.Int.IsKnown() {
				return stringOf(v), true
			}
			return v.Int.Text()
		}
		return "", false
	}
	if v.wide != 0 && verb == 'c' && v.Kind == ConstInt {
		v.Int = repeatTop(v.Int, max(v.Int.Width(), 8))
	} else if v.wide != 0 && (v.Kind != ConstInt || width != 0 || topBit(v.Int) != svint.Bit0) {
		return "", false // Int alone does not have all its digits
	}
	var n svint.Value
	switch v.Kind {
	case ConstInt:
		n = v.Int
	case ConstString:
		n = svint.FromString(v.Str)
	case ConstReal:
		n = svint.FromFloat64(math.Round(v.Real), 64, true)
	default:
		return "", false
	}
	if n.Width() == 0 {
		return "", false
	}
	switch verb {
	case 'c':
		// A string character is one byte, even above 127 (LRM 6.16, 21.2.1.1).
		return string([]byte{byteOf(n)}), true
	case 't':
		// A time, in the format $timeformat has not changed: decimal, in a
		// field of 20 (LRM 21.2.1.3, 20.4.3).
		if width < 0 {
			return pad(n.Decimal(), 20, ' '), true
		}
		return n.Decimal(), true
	case 'd':
		text := n.Decimal()
		if width < 0 {
			return pad(text, decimalWidth(n), ' '), true
		}
		return text, true
	case 'h', 'x':
		return trimDigits(n.Hex(), width), true
	case 'o':
		return trimDigits(n.Octal(), width), true
	case 'b':
		return trimDigits(n.Binary(), width), true
	}
	return "", false
}

// trimDigits keeps a radix rendering at its full width with no field width
// given, and otherwise drops its leading zeros (the field width then pads it).
func trimDigits(digits string, width int) string {
	if width < 0 {
		return digits
	}
	t := strings.TrimLeft(digits, "0")
	if t == "" {
		return "0"
	}
	return t
}

// decimalWidth is the number of characters %d uses for a value of n's width:
// those of its largest magnitude, and a sign if it is signed.
func decimalWidth(n svint.Value) int {
	w := n.Width()
	if n.Signed() {
		w--
	}
	digits := len(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(min(w, 4096))), big.NewInt(1)).String())
	if n.Signed() {
		digits++
	}
	return digits
}

func pad(s string, width int, with byte) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(string(with), width-len(s)) + s
}

// byteOf is the low eight bits of n, unknown bits read as 0.
func byteOf(n svint.Value) byte {
	var c byte
	for i := 0; i < 8 && i < n.Width(); i++ {
		if n.Bit(i) == svint.Bit1 {
			c |= 1 << i
		}
	}
	return c
}
