// lrm: 5.7
// expect: pass
// Integer and real literals are both numbers and mix in one expression.
module m;
  localparam real R = 3 + 1.5;
  localparam int I = 8'd3 + 2;
  if (R != 4.5) $error("real sum");
  if (I != 5) $error("int sum");
endmodule
