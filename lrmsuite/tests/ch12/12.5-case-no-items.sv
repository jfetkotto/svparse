// lrm: 12.5 A.6.7
// expect: error
// kind: syntax
// error-line: 8
// A case statement has at least one item (A.6.7 case_item).
module m;
  int s;
  initial case (s) endcase
endmodule
