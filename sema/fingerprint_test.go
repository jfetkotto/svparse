package sema

import (
	"sync"
	"testing"

	"github.com/jfetkotto/svparse/v2/svint"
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

// Each type is written with a tag, fixed-width numbers and length-prefixed
// strings, so types that differ only where a plain concatenation would run
// their parts together still differ, and equal shapes agree.
func TestFingerprintTellsShapesApart(t *testing.T) {
	logic := func(l, r int) *Integral {
		return &Integral{Base: BaseLogic, HasRange: true, Range: Range{Left: l, Right: r}}
	}
	members := func(names ...string) *Struct {
		s := &Struct{Packed: true}
		for _, n := range names {
			s.Members = append(s.Members, Member{Name: n, Type: logic(0, 0)})
		}
		return s
	}
	bit := &Integral{Base: BaseBit}
	w := &Symbol{Name: "W"}
	vif := func(v int64) *VirtualInterface {
		return &VirtualInterface{Interface: "i", params: map[*Symbol]Const{w: intConst(svint.FromInt64(32, v))}}
	}
	differ := [][2]Type{
		{logic(7, 0), logic(0, 7)},
		{logic(1, 23), logic(12, 3)},
		{logic(0, 0), &Integral{Base: BaseLogic}},
		{logic(0, 0), &Integral{Base: BaseLogic, Signed: true, HasRange: true}},
		{members("ab", "c"), members("a", "bc")},
		{members("a"), members("a", "")},
		{&PackedArray{Elem: &PackedArray{Elem: bit, Range: Range{Left: 3}}, Range: Range{Left: 1}},
			&PackedArray{Elem: &PackedArray{Elem: bit, Range: Range{Left: 1}}, Range: Range{Left: 3}}},
		{&PackedArray{Elem: bit, Range: Range{Left: 3}}, &UnpackedArray{Elem: bit, Range: Range{Left: 3}}},
		{&Queue{Elem: bit, Bound: -1}, &Queue{Elem: bit, Bound: 4}},
		{&AssocArray{Elem: bit}, &AssocArray{Elem: bit, Index: bit}},
		{&VirtualInterface{Interface: "ab", Modport: "c"}, &VirtualInterface{Interface: "a", Modport: "bc"}},
		{vif(4), vif(5)},
		{vif(4), &VirtualInterface{Interface: "i"}},
		{&Queue{Elem: vif(4), Bound: -1}, &Queue{Elem: vif(5), Bound: -1}},
		{&Struct{Members: []Member{{Name: "v", Type: vif(4)}}}, &Struct{Members: []Member{{Name: "v", Type: vif(5)}}}},
		{&Real{Kind: 0}, &Real{Kind: 1}},
		{&Struct{Packed: true}, &Union{Packed: true}},
	}
	for i, p := range differ {
		if Fingerprint(p[0]) == Fingerprint(p[1]) {
			t.Errorf("%d: %s and %s are alike", i, p[0], p[1])
		}
		if Identical(p[0], p[1]) {
			t.Errorf("%d: %s and %s are identical", i, p[0], p[1])
		}
	}
	alike := [][2]Type{
		{vif(4), vif(4)},
		{logic(7, 0), logic(7, 0)},
		{members("ab", "c"), members("ab", "c")},
		{&AssocArray{Elem: bit, Index: logic(3, 0)}, &AssocArray{Elem: bit, Index: logic(3, 0)}},
		{&VirtualInterface{Interface: "i", Modport: "m"}, &VirtualInterface{Interface: "i", Modport: "m"}},
	}
	for i, p := range alike {
		if Fingerprint(p[0]) != Fingerprint(p[1]) {
			t.Errorf("%d: two %s differ", i, p[0])
		}
	}
	// That one may be assigned the other is not for Identical to say.
	if !Matches(vif(4), vif(5)) || !Identical(vif(4), vif(4)) {
		t.Error("virtual interfaces match by name and are identical by value")
	}
	box := &Class{Name: "box"}
	spec := &Class{Name: "box", Generic: box, params: map[*Symbol]Const{w: intConst(svint.FromInt64(32, 1))}}
	if !Matches(box, spec) || Identical(box, spec) || Identical(spec, box) {
		t.Error("a class as declared matches its specializations and is none")
	}
}
