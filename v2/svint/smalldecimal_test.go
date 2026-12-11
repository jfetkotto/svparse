package svint

import (
	"math/big"
	"strings"
	"testing"
)

// bigDecimal is parseDecimal and parseBasedDecimal as they read every number,
// through big.Int, for comparing with the fast path for small ones.
func bigDecimal(digits string, width int, sized, signed, unsizedDecimal bool) (Value, bool) {
	n, ok := new(big.Int).SetString(digits, 10)
	if !ok || n.Sign() < 0 || digits[0] == '+' || digits[0] == '-' {
		return Value{}, false
	}
	switch {
	case unsizedDecimal:
		width, signed = max(32, n.BitLen()+1), true // an unsized decimal is signed
	case !sized:
		width = max(32, n.BitLen())
		if signed {
			width = max(32, n.BitLen()+1)
		}
	}
	v := FromBig(width, signed, n)
	return v, v.Valid()
}

// A decimal literal read by the fast path is the Value big.Int reading gives.
func FuzzSmallDecimal(f *testing.F) {
	for _, s := range []string{"0", "1", "32", "4294967295", "4294967296", "999999999999999999", "1000000000000000000", "1_000", "007"} {
		f.Add(s, 8, true, false)
		f.Add(s, 64, false, true)
	}
	f.Fuzz(func(t *testing.T, digits string, width int, sized, signed bool) {
		if width < 1 || width > 200 {
			return
		}
		clean := strings.ReplaceAll(digits, "_", "")
		if clean == "" || strings.Trim(clean, "0123456789") != "" || digits[0] == '_' {
			return
		}
		want, wok := bigDecimal(clean, 0, false, false, true)
		got, err := parseDecimal(digits)
		if wok != (err == nil) || (wok && (got.String() != want.String() || got.Width() != want.Width() || got.Signed() != want.Signed())) {
			t.Errorf("%q: %v (%d bits, signed %v, %v), big.Int gives %v (%d bits, signed %v)", digits, got, got.Width(), got.Signed(), err, want, want.Width(), want.Signed())
		}
		want, wok = bigDecimal(clean, width, sized, signed, false)
		got, err = parseBasedDecimal(clean, width, sized, signed)
		if wok != (err == nil) || (wok && (got.String() != want.String() || got.Width() != want.Width() || got.Signed() != want.Signed())) {
			t.Errorf("'d%q width %d sized %v signed %v: %v (%d bits), big.Int gives %v (%d bits)", clean, width, sized, signed, got, got.Width(), want, want.Width())
		}
	})
}
