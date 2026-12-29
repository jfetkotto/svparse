// lrm: 12.4 6.5
// expect: error
// kind: semantic
// error-line: 10
// One bit of N is 1, which makes it "a nonzero known value", so the statement is run.
module m #(logic [1:0] N = 2'b1x);
  logic v;
  assign v = 1;
  initial
    if (N) v = 0;
endmodule
module top;
  m u ();
endmodule
