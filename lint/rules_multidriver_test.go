package lint

import (
	"math/rand/v2"
	"testing"
	"time"
)

// meet divides the regions before comparing them, and must answer as comparing
// every one with every other does.
func TestMeetAgreesWithPairwise(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	region := func(spread int64) []selLevel {
		var out []selLevel
		depth := 1 + r.IntN(3)
		if r.IntN(400) == 0 {
			depth = 0 // the whole variable
		}
		for range depth {
			switch r.IntN(6) {
			case 0:
				out = append(out, selLevel{field: string(rune('a' + r.IntN(3)))})
			case 1:
				lo := r.Int64N(spread)
				out = append(out, selLevel{lo: lo, hi: lo + r.Int64N(4)})
			default:
				i := r.Int64N(spread)
				out = append(out, selLevel{lo: i, hi: i})
			}
		}
		return out
	}
	group := func(spread int64) []driver {
		ds := make([]driver, 1+r.IntN(40))
		for i := range ds {
			ds[i].region = region(spread)
		}
		return ds
	}
	found := map[bool]int{}
	for n := range 20000 {
		spread := int64(2 + r.IntN(2000))
		a, b := group(spread), group(spread)
		want := false
		for _, x := range a {
			for _, y := range b {
				want = want || overlaps(x.region, y.region)
			}
		}
		found[want]++
		if got := meet(&Context{}, a, b, 0); got != want {
			t.Fatalf("case %d: meet = %v, want %v\n%v\n%v", n, got, want, a, b)
		}
	}
	if found[true] < 1000 || found[false] < 1000 {
		t.Errorf("one-sided cases: %v", found)
	}
}

// Two statements that each write many bits, in generate loops, must not cost the
// product of the iterations.
func TestMeetManyIterations(t *testing.T) {
	const n = 200000
	var a, b, c, d []driver
	for i := range int64(n) {
		a = append(a, driver{region: []selLevel{{lo: 2 * i, hi: 2 * i}}})
		b = append(b, driver{region: []selLevel{{lo: 2*i + 1, hi: 2*i + 1}}})
		c = append(c, driver{region: []selLevel{{}, {lo: 2 * i, hi: 2 * i}}})
		d = append(d, driver{region: []selLevel{{}, {lo: 2*i + 1, hi: 2*i + 1}}})
	}
	start := time.Now()
	if meet(&Context{}, a, b, 0) || meet(&Context{}, c, d, 0) {
		t.Error("distinct bits overlap")
	}
	// The product of the iterations is 4e10 comparisons, hours of work; the
	// linear walk takes about a second, but some ten under the race detector
	// on a busy CI runner, so the limit leaves room for that.
	if took := time.Since(start); took > 60*time.Second {
		t.Errorf("took %v", took)
	}
}
