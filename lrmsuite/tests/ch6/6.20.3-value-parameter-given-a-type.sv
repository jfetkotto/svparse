// lrm: 6.20.2
// expect: error
// kind: semantic
module child #(parameter int P = 1) ();
endmodule
module m;
  child #(.P(int)) c ();
endmodule
