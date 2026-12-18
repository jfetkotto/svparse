// lrm: 9.3.4
// expect: error
// kind: syntax
// error-line: 7
// It is illegal to have both a label before a begin and a block name after it.
module m;
  initial lbl_a: begin : lbl_b
  end
endmodule
