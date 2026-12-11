package sema

import (
	"sync"
	"testing"
)

func fpStruct(width int) *Struct {
	return &Struct{Packed: true, Members: []Member{
		{Name: "a", Type: &Integral{Base: BaseLogic, HasRange: true, Range: Range{Left: width - 1}}},
		{Name: "b", Type: &Enum{Base: typeInt, Members: []EnumMember{{Name: "X"}}}},
	}}
}

// Fingerprint tells types apart by shape, and the value a struct keeps is the
// one worked out afresh, alone or within another type.
func TestFingerprintKept(t *testing.T) {
	a, b, c := fpStruct(8), fpStruct(8), fpStruct(9)
	if Fingerprint(a) != Fingerprint(b) {
		t.Error("two structs of one shape differ")
	}
	if Fingerprint(a) == Fingerprint(c) {
		t.Error("structs with members of different widths are alike")
	}
	if Fingerprint(a) != Fingerprint(fpStruct(8)) {
		t.Error("the kept value differs from a fresh one")
	}
	arr := func(s *Struct) Type { return &UnpackedArray{Elem: s, Range: Range{Left: 3}} }
	if Fingerprint(arr(a)) != Fingerprint(arr(fpStruct(8))) {
		t.Error("an array of a struct that kept its value differs from one of a fresh struct")
	}
	if Fingerprint(arr(a)) == Fingerprint(arr(c)) {
		t.Error("arrays of different structs are alike")
	}
	if Fingerprint(a) == Fingerprint(arr(a)) {
		t.Error("a struct and an array of it are alike")
	}
}

// The first goroutines to ask for a struct's fingerprint agree on it.
func TestFingerprintConcurrent(t *testing.T) {
	want := Fingerprint(fpStruct(16))
	s := fpStruct(16)
	var wg sync.WaitGroup
	got := make([]uint64, 8)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = Fingerprint(&PackedArray{Elem: s, Range: Range{Left: 1}})
			if Fingerprint(s) != want {
				t.Error("a goroutine saw another value")
			}
		}()
	}
	wg.Wait()
	for _, g := range got[1:] {
		if g != got[0] {
			t.Fatal("goroutines disagree on a fingerprint")
		}
	}
}
