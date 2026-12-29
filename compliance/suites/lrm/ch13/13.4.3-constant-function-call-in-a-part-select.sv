// lrm: 13.4.3 11.5.1 11.4.12.1 9.2.2.2
// expect: pass
// The bounds of a part-select, the width of an indexed one and a replication
// multiplier are constant expressions, so the calls in them are evaluated at
// elaboration time and neither always_comb assigns the result of f.
module top #(int N = 2) (input logic [7:0] a, output logic [7:0] b, c);
  function int f(int a);
    f = a + 1;
  endfunction
  always_comb b = a[f(N):0];
  always_comb c = a[1+:f(N)] | {f(N){a[0]}};
endmodule
