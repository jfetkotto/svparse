// lrm: 5.7 5.7.1 5.7.2
// expect: pass
// Integer and real literals are both numbers and mix in an expression.
module m;
  localparam real R = 3 + 1.5;
  localparam int I = 8'd3 + 2;
  if (R != 4.5) $error("real sum");
  if (I != 5) $error("int sum");
endmodule
