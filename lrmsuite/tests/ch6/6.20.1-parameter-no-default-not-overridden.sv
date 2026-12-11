// lrm: 6.20.1
// expect: error
// kind: semantic
module child #(parameter int P) ();
endmodule
module m;
  child c ();
endmodule
