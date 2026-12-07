package elab

import (
	"strings"
	"testing"
)

// A slice of an unpacked array is an unpacked array (LRM 7.4.6).
func TestUnpackedArraySlice(t *testing.T) {
	d := mustElab(t, `module top;
  localparam byte A [5] = '{1, 2, 3, 4, 5};
  localparam byte D [4:0] = '{5, 4, 3, 2, 1};
  localparam byte C [2] = A[1:2];
  localparam byte P [2] = A[1+:2];
  localparam byte M [2] = A[2-:2];
  localparam byte DC [2] = D[3:2];
  localparam byte DP [2] = D[1+:2];
  localparam byte DM [2] = D[4-:2];
  localparam byte OUT [2] = A[4:5];
  localparam int R [3][2] = '{'{1, 2}, '{3, 4}, '{5, 6}};
  localparam int RS [2][2] = R[1:2];
  function automatic byte last();
    byte v [4] = '{1, 2, 3, 4};
    byte w [2] = v[2:3];
    v[2] = 9;            // the slice keeps the old value
    return w[0] * 10 + w[1];
  endfunction
  localparam byte F = last();
endmodule
`, Options{})
	top := d.Find("top")
	for name, want := range map[string]string{
		"C": "'{8'sh02, 8'sh03}", "P": "'{8'sh02, 8'sh03}", "M": "'{8'sh02, 8'sh03}",
		"DC": "'{8'sh04, 8'sh03}", "DP": "'{8'sh03, 8'sh02}", "DM": "'{8'sh05, 8'sh04}",
		"OUT": "'{8'sh05, 8'sh00}",
		"RS":  "'{'{32'sh00000003, 32'sh00000004}, '{32'sh00000005, 32'sh00000006}}",
		"F":   "8'sh22",
	} {
		if got := paramStr(top, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestReversedSlice(t *testing.T) {
	_, ds := elaborate(t, `module top;
  localparam int A [4] = '{1, 2, 3, 4};
  localparam int B [2] = A[2:1];
endmodule
`, Options{})
	for _, d := range ds {
		if strings.Contains(d.Message, "other way") {
			return
		}
	}
	t.Fatalf("diagnostics: %v", ds)
}
