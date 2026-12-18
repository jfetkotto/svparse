// lrm: 9.3.4
// expect: error
// kind: syntax
// error-line: 7
// A generate block named before its begin cannot also be named after it.
module m;
  if (1) lbl_a: begin : lbl_b
    wire w;
  end
endmodule
