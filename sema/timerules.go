package sema

import (
	"regexp"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

var timeLiteral = regexp.MustCompile(`^(\d+)(s|ms|us|ns|ps|fs)$`)

var timeExponent = map[string]int{"s": 0, "ms": -3, "us": -6, "ns": -9, "ps": -12, "fs": -15}

// timeRules checks the timeunit and timeprecision declarations of a design
// element: the first of each before anything else in it, any later one
// matching it, with a magnitude of 1, 10 or 100, and a precision no coarser
// than the unit (LRM 3.14.2.2).
func (c *nameChecker) timeRules(body []ast.Decl) {
	if c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	exponent := func(lit string) (int, bool) {
		m := timeLiteral.FindStringSubmatch(strings.ReplaceAll(lit, " ", ""))
		if m == nil {
			return 0, false
		}
		mag, ok := map[string]int{"1": 0, "10": 1, "100": 2}[m[1]]
		return mag + timeExponent[m[2]], ok
	}
	var unit, prec int
	haveUnit, havePrec, other := false, false, false
	for _, d := range body {
		t, ok := d.(*ast.TimeUnit)
		if !ok {
			other = true
			continue
		}
		e, ok := exponent(t.Value)
		if !ok {
			add("3.14.2.2", t.Pos(), t.Keyword+" takes a magnitude of 1, 10 or 100 and a time unit")
			continue
		}
		// What the declaration states: a timeunit gives the unit, and the
		// precision too when written "unit / precision". The first of each
		// opens the element; one that comes again may follow other items, but
		// shall match the earlier one (LRM 3.14.2.2).
		type fact struct {
			name     string
			e        int
			have     *bool
			previous *int
		}
		facts := []fact{{"time unit", e, &haveUnit, &unit}}
		switch {
		case t.Keyword == "timeprecision":
			facts = []fact{{"time precision", e, &havePrec, &prec}}
		case t.Divisor != "":
			if pe, ok := exponent(t.Divisor); ok {
				facts = append(facts, fact{"time precision", pe, &havePrec, &prec})
			}
		}
		reported := false
		for _, f := range facts {
			switch {
			case *f.have && *f.previous != f.e:
				if !reported {
					add("3.14.2.2", t.Pos(), "the "+f.name+" does not match the one declared earlier in this element")
					reported = true
				}
			case !*f.have:
				if other && !reported {
					add("3.14.2.2", t.Pos(), t.Keyword+" comes before the other items of its element")
					reported = true
				}
				*f.have, *f.previous = true, f.e
			}
		}
		if reported {
			continue
		}
		if haveUnit && havePrec && prec > unit {
			add("3.14.2.2", t.Pos(), "the time precision is no coarser than the time unit")
		}
	}
}
