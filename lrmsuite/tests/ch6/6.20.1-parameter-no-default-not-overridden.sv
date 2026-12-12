// lrm: 6.20.1
// expect: error
// kind: semantic
// error-line: 5 8
module child #(parameter int P) ();
endmodule
module m;
  child c ();
endmodule
