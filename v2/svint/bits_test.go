package svint

import (
	"math/rand/v2"
	"testing"
)

func randomValue(r *rand.Rand, width int, signed bool) Value {
	v := raw(width, signed)
	for i := 0; i < width; i++ {
		v.set(i, Bit(r.IntN(4)))
	}
	return v
}

// The word-at-a-time operations agree with doing the same a bit at a time.
func TestWordCopiesAgainstBits(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	// Widths around word boundaries are as likely as any other.
	width := func() int {
		if r.IntN(2) == 0 {
			return []int{1, 63, 64, 65, 127, 128, 129, 192}[r.IntN(8)]
		}
		return 1 + r.IntN(300)
	}
	check := func(what string, got, want Value) {
		t.Helper()
		if got.width != want.width || got.signed != want.signed {
			t.Fatalf("%s: got %d bits signed %v, want %d signed %v", what, got.width, got.signed, want.width, want.signed)
		}
		for i := range want.a {
			if got.a[i] != want.a[i] || got.b[i] != want.b[i] {
				t.Fatalf("%s: got %v, want %v", what, got, want)
			}
		}
	}
	for range 20000 {
		x := randomValue(r, width(), r.IntN(2) == 0)
		y := randomValue(r, width(), false)

		// Slices partly or wholly outside the value read x there.
		lsb := r.IntN(x.width+140) - 70
		msb := lsb + r.IntN(200)
		want := raw(msb-lsb+1, false)
		for i := 0; i <= msb-lsb; i++ {
			want.set(i, x.Bit(lsb+i))
		}
		check("slice", Slice(x, msb, lsb), want)

		want = raw(x.width+y.width, false)
		for i := 0; i < want.width; i++ {
			if i < y.width {
				want.set(i, y.Bit(i))
			} else {
				want.set(i, x.Bit(i-y.width))
			}
		}
		check("concat", Concat(x, y), want)

		n := 1 + r.IntN(5)
		want = raw(n*x.width, false)
		for i := 0; i < want.width; i++ {
			want.set(i, x.Bit(i%x.width))
		}
		check("replicate", Replicate(n, x), want)

		w := width()
		want = raw(w, x.signed)
		for i := 0; i < w; i++ {
			switch {
			case i < x.width:
				want.set(i, x.Bit(i))
			case x.signed:
				want.set(i, x.Bit(x.width-1))
			}
		}
		check("resize", x.Resize(w), want)

		k := r.IntN(x.width + 10)
		amt := FromUint64(32, uint64(k))
		for _, op := range []struct {
			name        string
			got         Value
			left, arith bool
		}{{"shl", Shl(x, amt), true, false}, {"shr", Shr(x, amt), false, false}, {"ashr", Sshr(x, amt), false, true}} {
			want = raw(x.width, x.signed)
			for i := 0; i < x.width; i++ {
				src := i + k
				if op.left {
					src = i - k
				}
				switch {
				case src >= 0 && src < x.width:
					want.set(i, x.Bit(src))
				case !op.left && op.arith && x.signed:
					want.set(i, x.Bit(x.width-1))
				}
			}
			check(op.name, op.got, want)
		}
	}
}
