// lrm: 6.20.2
// expect: error
// kind: semantic
// error-line: 8
module child #(parameter int P = 1) ();
endmodule
module m;
  child #(.P(int)) c ();
endmodule
