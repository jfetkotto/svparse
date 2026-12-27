package elab

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// enumWidthCase is an enum with a base type of one width, and what LRM 6.19 says
// of it: a kind of error and the member it is about, for each.
type enumWidthCase struct {
	name, src string
	want      []string
}

// enumWidthCases judges enums at the ends of what bases of many widths hold. The
// expected results are worked out on whole numbers, not on bits as in sema.
func enumWidthCases() []enumWidthCase {
	num := func(n int64) *big.Int { return big.NewInt(n) }
	pow := func(n int) *big.Int { return new(big.Int).Lsh(num(1), uint(n)) }
	add := func(a *big.Int, n int64) *big.Int { return new(big.Int).Add(a, num(n)) }

	// A member is a name, how many it stands for (0 is one, with no range), and
	// its value if it has one: a number, or bits with an x or z among them.
	type member struct {
		name  string
		count int
		n     *big.Int
		bits  string
		text  string // the value as written, if not a parameter
	}
	var cases []enumWidthCase
	for _, w := range []int{1, 2, 4, 31, 32, 33, 62, 63, 64, 65, 127, 128, 129, 200} {
		for _, signed := range []bool{false, true} {
			for _, fourState := range []bool{false, true} {
				lo, hi := num(0), add(pow(w), -1)
				sign, ones := "", hi
				if signed {
					lo, hi = new(big.Int).Neg(pow(w-1)), add(pow(w-1), -1)
					sign, ones = "signed ", num(-1)
				}
				word := "bit"
				if fourState {
					word = "logic"
				}
				val := func(name string, n *big.Int) member { return member{name: name, n: n} }
				run := func(name string, count int, n *big.Int) member { return member{name: name, count: count, n: n} }
				next := func(name string) member { return member{name: name} }
				fill := func(name, text string) member {
					if text == "'0" {
						return member{name: name, n: num(0), text: text}
					}
					if text == "'1" {
						return member{name: name, n: ones, text: text}
					}
					return member{name: name, bits: strings.Repeat(text[1:], w), text: text}
				}
				// sized is n as a literal of the size of the base, which is the
				// only size that a sized literal may have here (LRM 6.19).
				sized := func(name string, n *big.Int) member {
					s := ""
					if signed {
						s = "s"
					}
					p := new(big.Int).Mod(n, pow(w))
					return member{name: name, n: n, text: fmt.Sprintf("%d'%sh%x", w, s, p)}
				}
				some := func(name string, first byte) member {
					b := string(first) + strings.Repeat("1", w-1)
					return member{name: name, bits: b, text: fmt.Sprintf("%d'b%s", w, b)}
				}
				minus := member{name: "B", n: num(-1), text: "-1"}
				if w >= 32 {
					minus.n = ones // the cast drops no bit of the 32
				}

				rows := map[string][]member{
					"repeat of the greatest":     {val("A", hi), val("B", hi)},
					"repeat of the least":        {val("A", lo), val("B", lo)},
					"repeat of a literal":        {sized("A", hi), sized("B", hi)},
					"repeat of all ones":         {fill("A", "'1"), fill("B", "'1")},
					"repeat of minus one":        {fill("A", "'1"), minus},
					"repeat after three":         {val("A", hi), val("B", lo), val("C", hi)},
					"repeat counted":             {val("A", add(hi, -1)), next("B"), val("C", hi)},
					"repeat counted onto":        {val("A", hi), val("B", add(hi, -1)), next("C")},
					"repeat counted from none":   {next("A"), next("B"), val("C", num(1))},
					"counted from all ones":      {fill("A", "'1"), next("B"), fill("C", "'0")},
					"past the greatest":          {val("A", hi), next("B")},
					"past the greatest, more":    {val("A", hi), next("B"), next("C"), val("D", lo), next("E")},
					"counted past the greatest":  {val("A", add(hi, -1)), next("B"), next("C")},
					"counted past from none":     {next("A"), next("B"), next("C")},
					"one too great":              {val("A", add(hi, 1))},
					"one too small":              {val("A", add(lo, -1))},
					"too great and counted from": {val("A", add(hi, 1)), next("B"), val("C", lo)},
					"both ends":                  {val("A", lo), val("B", hi)},
					"both ends, other way":       {val("A", hi), val("B", lo)},
					"both ends as literals":      {sized("A", lo), sized("B", hi)},
					"least and counted":          {val("A", lo), next("B")},
					"greatest counted to":        {val("A", add(hi, -1)), next("B")},
					"range to the greatest":      {run("A", 3, add(hi, -2))},
					"range past the greatest":    {run("A", 3, add(hi, -1))},
					"range from the greatest":    {run("A", 2, hi)},
					"range of one, then past":    {run("A", 1, hi), next("B")},
					"range, then past":           {run("A", 2, add(hi, -1)), next("B")},
					"range from the least":       {run("A", 2, lo), val("B", hi)},
					"range repeated":             {run("A", 2, add(hi, -1)), val("B", hi)},
					"range onto another":         {val("A", hi), run("B", 2, add(hi, -1))},
					"range with no value":        {next("Z"), {name: "A", count: 3}},
					"range too great":            {run("A", 2, add(hi, 1))},
					"x":                          {fill("A", "'x")},
					"x and z":                    {fill("A", "'x"), fill("B", "'z")},
					"x twice":                    {fill("A", "'x"), fill("B", "'z"), fill("C", "'x")},
					"z twice":                    {fill("A", "'z"), fill("B", "'z")},
					"x at the top":               {some("A", 'x'), some("B", 'z'), val("C", hi)},
					"x at the top twice":         {some("A", 'x'), some("B", 'x')},
					"x, then none":               {fill("A", "'x"), next("B"), val("C", hi)},
					"x, then a value":            {fill("A", "'x"), val("B", lo), next("C")},
					"range from x":               {{name: "A", count: 2, bits: strings.Repeat("x", w), text: "'x"}, val("B", lo)},
				}
				// Where the count passes from one word to the next.
				for _, at := range []int{31, 32, 62, 63, 64} {
					if at < w-1 {
						rows[fmt.Sprintf("counted over bit %d", at)] = []member{val("A", add(pow(at), -1)), next("B"), val("C", pow(at))}
						rows[fmt.Sprintf("apart from bit %d on", at)] = []member{val("A", num(1)), val("B", add(pow(at), 1))}
					}
				}
				if signed {
					rows["counted over zero"] = []member{val("A", num(-1)), next("B"), val("C", num(0))}
				}

				for name, members := range rows {
					var params, list, want []string
					used := map[string]bool{}
					var last *big.Int // the value of the member before, nil if not known
					lastX := false
					for i, m := range members {
						item := m.name
						if m.count > 0 {
							item += fmt.Sprintf("[%d]", m.count)
						}
						first := num(0)
						switch {
						case m.bits != "" || m.n != nil:
							if m.text == "" {
								// Two bits more than the base, and as signed.
								m.text = "P" + m.name
								params = append(params, fmt.Sprintf("localparam logic %s[%d:0] %s = %d'h%x;", sign, w+1, m.text, w+2, new(big.Int).Mod(m.n, pow(w+2))))
							}
							item += " = " + m.text
							first, lastX = m.n, false
						case i > 0 && last != nil:
							first = add(last, 1)
						case i > 0:
							first = nil
						}
						list = append(list, item)
						say := func(kind string) { want = append(want, kind+" "+m.name) }
						if m.bits != "" {
							last, lastX = nil, true
							switch {
							case !fourState:
								say("2-state")
								continue
							case used[m.bits]:
								say("repeat")
							}
							used[m.bits] = true
							if m.count > 1 {
								say("needs")
							}
							continue
						}
						last = nil
						if first == nil {
							if lastX {
								say("needs")
							}
							continue
						}
						if m.n != nil && (first.Cmp(lo) < 0 || first.Cmp(hi) > 0) {
							say("range")
							continue
						}
						for k := range max(m.count, 1) {
							v := add(first, int64(k))
							if last = v; v.Cmp(hi) > 0 {
								say("past")
								last = nil
								break
							}
							if used[v.String()] {
								say("repeat")
							}
							used[v.String()] = true
						}
					}
					base := fmt.Sprintf("%s %s[%d:0]", word, sign, w-1)
					cases = append(cases, enumWidthCase{
						name: base + " " + name,
						src:  "module m; " + strings.Join(params, " ") + "\nenum " + base + " {" + strings.Join(list, ", ") + "} v; endmodule",
						want: want,
					})
				}
			}
		}
	}
	return cases
}

var enumErrors = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"past", regexp.MustCompile(`^the value -?\d+ of enum member "([A-Z])\d*" does not fit`)},
	{"past", regexp.MustCompile(`^enum member "([A-Z])\d*" follows the greatest value`)},
	{"range", regexp.MustCompile(`^the value of enum member "([A-Z])\d*" does not fit`)},
	{"repeat", regexp.MustCompile(`^enum member "([A-Z])\d*" has the same value`)},
	{"needs", regexp.MustCompile(`^enum member "([A-Z])\d*" follows a member with an x or z`)},
	{"2-state", regexp.MustCompile(`^enum member "([A-Z])\d*" has an x or z value but`)},
}

// The values of an enum are compared, and held against the ends of its base type,
// in all the bits of that type, whatever its width is (LRM 6.19).
func TestEnumsOfEveryWidth(t *testing.T) {
	for _, c := range enumWidthCases() {
		var got []string
		for _, msg := range messages(t, c.src) {
			kind := msg
			for _, e := range enumErrors {
				if m := e.re.FindStringSubmatch(msg); m != nil {
					kind = e.kind + " " + m[1]
					break
				}
			}
			got = append(got, kind)
		}
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q\n%s", c.name, got, c.want, c.src)
		}
	}
}

// What a cast to the base type drops from a value with x or z bits, and errors
// that must not bring others with them.
func TestEnumValuesNotJudgedTwice(t *testing.T) {
	const (
		range4  = `the value of enum member "A" does not fit the base type, which holds 0 to 15`
		range4s = `the value of enum member "A" does not fit the base type, which holds -8 to 7`
		early   = `"Y1" is used before its declaration`
	)
	for _, c := range []struct {
		src  string
		want []string
	}{
		// An unsized 'bx is an x in each of 32 bits or more (LRM 5.7.1), and an x
		// is not a nonzero bit; of a signed base, the bits must equal the sign.
		{"enum logic [1:0] {A = 'bx, B = 'bz} v;", nil},
		{"enum logic signed [1:0] {A = 'bx, B = 'bz} v;", nil},
		{"localparam logic [7:0] P = 8'bxxxx_0001; enum logic [3:0] {A = P} v;", nil},
		{"localparam logic [7:0] P = 8'bx1xx_0001; enum logic [3:0] {A = P} v;", []string{range4}},
		{"localparam logic signed [7:0] P = 8'bxxxx_x001; enum logic signed [3:0] {A = P} v;", nil},
		{"localparam logic signed [7:0] P = 8'bxxxx_0001; enum logic signed [3:0] {A = P} v;", []string{range4s}},
		{"enum logic [3:0] {A = 1_0'd3} v;", []string{`the value of enum member "A" is 10 bits wide, the base type is 4`}},

		// The value of a member read too early is not known (LRM 6.19, 6.5).
		{"enum {Y0 = Y1, Y1 = 3} v;", []string{early}},
		{"enum {Y0 = Y1 + 1, Y1 = 3, Y2} v;", []string{early}},
		{"enum {Y0 = Y1, Y1 = 3, Y2 = Y0, Y3 = 4} v;", []string{early}},
		{"enum {Y0 = Y1, Y4, Y1 = 3, Y2 = 4} v;", []string{early}},
		{"enum bit [1:0] {Y0 = Y1 + 1, Y1 = 3} v;", []string{early}},
		{"enum {Y0 = Y1, Y1 = 3, Y2 = 3} v;", []string{early, `enum member "Y2" has the same value 3 as "Y1"`}},
	} {
		slices.Sort(c.want)
		if got := messages(t, "module m; "+c.src+" endmodule"); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.src, got, c.want)
		}
	}
}
