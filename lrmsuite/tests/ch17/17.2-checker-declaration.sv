// lrm: 17.2
// expect: pass
checker c1;
endchecker
checker c2 (logic a, b, event clk);
  assert property (@clk a |-> b);
endchecker : c2
checker c3 (input logic a, property p, sequence s, untyped u, output logic o = 1'b0);
  logic v;
  rand bit [3:0] r;
  let l = a;
endchecker
module m; endmodule
