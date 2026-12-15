// lrm: 6.20.2 23.10.2
// expect: error
// kind: semantic
// error-line: 8
module child #(parameter int A = 1) ();
endmodule
module m;
  child #(1, 2) c ();
endmodule
