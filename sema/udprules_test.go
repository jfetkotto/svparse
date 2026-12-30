package sema

import (
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

func TestUDPRowOverlap(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		conflict            bool
	}{
		{"wildcard x", "?::0", "X::1", true},
		{"binary excludes x", "B::0", "x::1", false},
		{"uppercase potential posedge", "P1:1:0", "(X1)1:1:1", true},
		{"negative shorthand", "N1:1:0", "(1x)1:1:1", true},
		{"disjoint edges", "p1:1:0", "n1:1:1", false},
		{"steady value is no transition", "(00):?:0", "*:?:1", false},
		{"different triggering inputs", "r?:?:0", "?r:?:1", false},
		{"level takes precedence", "1?:?:0", "r?:?:1", false},
		{"hold agrees", "1?:0:-", "10:0:0", false},
		{"hold overlaps wildcard state", "1?:b:-", "10:?:0", true},
		{"hold agrees for x", "1?:X:-", "10:X:x", false},
		{"disjoint states", "1?:0:0", "10:1:1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			makeRow := func(s string) *ast.UDPRow {
				fields := strings.Split(s, ":")
				var inputs []string
				for i := 0; i < len(fields[0]); {
					end := i + 1
					if fields[0][i] == '(' {
						end = i + 4
					}
					inputs = append(inputs, fields[0][i:end])
					i = end
				}
				return &ast.UDPRow{Inputs: inputs, Current: fields[1], Next: fields[2]}
			}
			a, b := makeRow(tc.first), makeRow(tc.second)
			for _, dense := range []bool{false, true} {
				for range 2 {
					c := udpOverlapCheck{remaining: 1024, dense: dense, groups: make(map[udpOverlapKey]*udpOverlapGroup)}
					if c.add(a) || c.add(b) != tc.conflict {
						t.Fatalf("overlap of %v and %v, want conflict %t", a, b, tc.conflict)
					}
					a, b = b, a
				}
			}
		})
	}
}

func TestUDPRowOverlapTraversesOnlyMatchingPrefixes(t *testing.T) {
	// A large table of disjoint concrete rows must not exhaust its search
	// budget. Exhaustive pairwise scanning would need millions of checks.
	c := udpOverlapCheck{remaining: 1 << 18, groups: make(map[udpOverlapKey]*udpOverlapGroup)}
	for i := range 4096 {
		s := strconv.FormatInt(int64(i), 2)
		s = strings.Repeat("0", 12-len(s)) + s
		r := &ast.UDPRow{Inputs: strings.Split(s, ""), Next: strconv.Itoa(i % 2)}
		if c.add(r) || c.remaining <= 0 {
			t.Fatalf("disjoint row %d caused a conflict or exceeded budget", i)
		}
	}
}

// Primitive rules of LRM chapter 29.
func TestUDPRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"conflicting rows", "primitive p (output y, input a); table 0 : 1; 0 : 0; endtable endprimitive", "invalid-type"},
		{"output not first", "primitive p (input a, output y); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"row too short", "primitive p (output y, input a, b); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"vector port", "primitive p (output y, input [3:0] a); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"inout", "primitive p (output y, inout a); table 0 : 1; endtable endprimitive", "invalid-type,invalid-type"},
		{"bad initial", "primitive p (output reg q, input d); initial q = 2; table 0 : ? : 0; endtable endprimitive", "invalid-type"},
		{"initial on a combinational one", "primitive p (output q, input d); initial q = 1'b0; table 0 : 1; endtable endprimitive", "invalid-type"},
		{"sequential row too short", "primitive p (output reg q, input d); table 0 : 0; endtable endprimitive", "invalid-type"},
		{"good combinational", "primitive p (output y, input a, b); table 0 0 : 0; 1 1 : 1; endtable endprimitive", ""},
		{"good sequential", "primitive p (output reg q, input d); initial q = 1'b0; table 0 : ? : 0; 1 : ? : 1; endtable endprimitive", ""},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if ds := checkNames(t, c.src); len(ds) > 0 {
			if got != "" {
				got += ","
			}
			got += codes(ds)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUDPRowOverlapPrunesByLaterInput(t *testing.T) {
	// Every wildcard prefix is repeated with outputs separated by the last
	// input. A prefix-only search would spend the budget on this legal table.
	c := udpOverlapCheck{remaining: 1 << 24, groups: make(map[udpOverlapKey]*udpOverlapGroup)}
	const symbols = "0b?"
	fields := make([]string, 9)
	for i := range 6561 { // 3^8
		v := i
		for j := range 8 {
			fields[j] = symbols[v%3 : v%3+1]
			v /= 3
		}
		for _, last := range []string{"0", "1"} {
			fields[8] = last
			if c.add(&ast.UDPRow{Inputs: fields, Next: last}) || c.remaining <= 0 {
				t.Fatalf("disjoint row %v caused a conflict or exceeded budget", fields)
			}
		}
	}
}

func TestUDPRowOverlapKeepsDisjointWildcardCombinations(t *testing.T) {
	// Opposing outputs use both levels in each suffix column, but the
	// complete suffix pairs are disjoint.
	c := udpOverlapCheck{remaining: 1 << 24, dense: true}
	const symbols = "0b?"
	fields := make([]string, 9)
	for i := range 1500 {
		v := i
		for j := range 7 {
			fields[j] = symbols[v%3 : v%3+1]
			v /= 3
		}
		for j := range 4 {
			fields[7], fields[8] = strconv.Itoa(j/2), strconv.Itoa(j%2)
			output := strconv.Itoa(j/2 ^ j%2)
			if c.add(&ast.UDPRow{Inputs: fields, Next: output}) || c.remaining <= 0 {
				t.Fatalf("disjoint row %v caused a conflict or exceeded budget", fields)
			}
		}
	}
}
