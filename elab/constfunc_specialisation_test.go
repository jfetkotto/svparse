package elab

import "testing"

// A constant function reads parameter-typed names with the types of the
// instance it is called from, not of the first instance to call it (LRM
// 13.4.3).
func TestConstantFunctionPerSpecialisation(t *testing.T) {
	const src = `
module byparam #(parameter int NS = 2, parameter bit [NS-1:0] CONN = '1) ();
  function automatic int count();
    int n = 0;
    for (int s = 0; s < NS; s++)
      if (CONN[s]) n++;
    return n;
  endfunction
  localparam int COUNT = count();
endmodule
module byformal #(parameter int NS = 2) ();
  function automatic int count(input bit [NS-1:0] conn);
    int n = 0;
    for (int s = 0; s < NS; s++)
      if (conn[s]) n++;
    return n;
  endfunction
  localparam int COUNT = count('1);
endmodule
module bylocal #(parameter int NS = 2) ();
  function automatic int count();
    bit [NS-1:0] all;
    all = '1;
    return $countones(all);
  endfunction
  localparam int COUNT = count();
endmodule
module top;
  byparam #(.NS(2), .CONN(2'b11))   p2 ();
  byparam #(.NS(4), .CONN(4'b1111)) p4 ();
  byformal #(.NS(2)) f2 ();
  byformal #(.NS(4)) f4 ();
  bylocal #(.NS(4)) l4 ();
  bylocal #(.NS(2)) l2 ();
endmodule`
	d := mustElab(t, src, Options{})
	for path, want := range map[string]string{
		"top.p2": "32'sh00000002", "top.p4": "32'sh00000004",
		"top.f2": "32'sh00000002", "top.f4": "32'sh00000004",
		"top.l2": "32'sh00000002", "top.l4": "32'sh00000004",
	} {
		if got := paramStr(d.Find(path), "COUNT"); got != want {
			t.Errorf("%s: COUNT = %s, want %s", path, got, want)
		}
	}
}
