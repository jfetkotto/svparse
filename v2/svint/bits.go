package svint

// Moving runs of bits between Values a word at a time. A constant function
// that fills a wide vector bit by bit rebuilds it with a slice and a
// concatenation on every write, so these must not cost a call per bit.

// bitsAt reads the 64 bits of plane p from bit pos up; bits past its end read
// as 0.
func bitsAt(p []uint64, pos int) uint64 {
	w, s := pos/64, uint(pos%64)
	if w >= len(p) {
		return 0
	}
	x := p[w] >> s
	if s != 0 && w+1 < len(p) {
		x |= p[w+1] << (64 - s)
	}
	return x
}

// putBits writes the low n bits of x, 1 <= n <= 64, into plane p at bit pos.
// All n bits must lie inside p.
func putBits(p []uint64, pos, n int, x uint64) {
	w, s := pos/64, uint(pos%64)
	m := ^uint64(0) >> (64 - uint(n))
	x &= m
	p[w] = p[w]&^(m<<s) | x<<s
	if int(s)+n > 64 {
		r := 64 - s
		p[w+1] = p[w+1]&^(m>>r) | x>>r
	}
}

// copyBits copies n bits of src, from bit from up, into dst at bit to. dst
// must be a Value under construction, and the bits must lie inside both.
func copyBits(dst Value, to int, src Value, from, n int) {
	for n > 0 {
		k := min(n, 64)
		putBits(dst.a, to, k, bitsAt(src.a, from))
		putBits(dst.b, to, k, bitsAt(src.b, from))
		to, from, n = to+k, from+k, n-k
	}
}

// fillBits sets bits lo up to but not including hi of a Value under
// construction to b.
func fillBits(dst Value, lo, hi int, b Bit) {
	var a, u uint64
	if b&1 != 0 {
		a = ^uint64(0)
	}
	if b&2 != 0 {
		u = ^uint64(0)
	}
	for lo < hi {
		k := min(hi-lo, 64)
		putBits(dst.a, lo, k, a)
		putBits(dst.b, lo, k, u)
		lo += k
	}
}
