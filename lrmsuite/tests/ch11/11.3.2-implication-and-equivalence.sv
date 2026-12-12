// lrm: 11.3.2 11.4.7
// expect: pass
module m;
  logic a, b, c;
  localparam bit I = 1 -> 0;
  localparam bit E = 1 <-> 1;
  initial c = (a -> b) <-> (!a || b);
  if (I != 0 || E != 1) $error("implication");
endmodule
