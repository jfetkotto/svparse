// lrm: 9.3.4
// expect: error
// kind: syntax
// error-line: 8
// The same holds for a fork: a label before it and a name after it are both given.
module m;
  initial begin
    lbl_a: fork : lbl_b
    join
  end
endmodule
