package elab

import "testing"

// An explicit cast between bit-stream types of one size is legal (LRM 6.24.3),
// such as between unpacked arrays of two different enums.
func TestBitStreamCast(t *testing.T) {
	d := mustElab(t, `package a; typedef enum logic [3:0] {A0, A1, A2} e_t; endpackage
package b; typedef enum logic [3:0] {B0, B1, B2} e_t; endpackage
module child #(parameter b::e_t T [2:0] = '{b::B0, b::B0, b::B0}) ();
endmodule
module top;
  localparam a::e_t SRC [2:0] = '{a::A2, a::A1, a::A0};
  typedef b::e_t arr_t [2:0];
  typedef byte bytes_t [4];
  typedef bit [15:0] halves_t [2];
  child #(.T(arr_t'(SRC))) u ();
  localparam bytes_t B = '{8'h12, 8'h34, 8'h56, 8'h78};
  localparam halves_t H = halves_t'(B);
  localparam int I = int'(B);
  localparam bytes_t R = bytes_t'(32'h01020304);
endmodule
`, Options{})
	top := d.Find("top")
	for node, c := range map[*Node]map[string]string{
		d.Find("top.u"): {"T": "'{4'h2, 4'h1, 4'h0}"},
		top: {
			"H": "'{16'h1234, 16'h5678}",
			"I": "32'sh12345678",
			"R": "'{8'sh01, 8'sh02, 8'sh03, 8'sh04}",
		},
	} {
		for name, want := range c {
			if got := paramStr(node, name); got != want {
				t.Errorf("%s = %s, want %s", name, got, want)
			}
		}
	}
}

// A cast between sizes that differ is still an error.
func TestBitStreamCastSizeMismatch(t *testing.T) {
	_, ds := elaborate(t, `module top;
  typedef byte three_t [3];
  typedef shortint four_t [2];
  localparam three_t A = '{1, 2, 3};
  localparam four_t B = four_t'(A);
endmodule
`, Options{})
	if len(ds) == 0 {
		t.Fatal("a cast from 24 bits to 32 was accepted")
	}
}
