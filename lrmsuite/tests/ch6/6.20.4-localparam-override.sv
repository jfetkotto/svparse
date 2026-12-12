// lrm: 6.20.4
// expect: error
// kind: semantic
// error-line: 10
// A localparam cannot be overridden by an instance.
module child #(parameter int A = 1);
  localparam int L = 2;
endmodule
module m;
  child #(.L(3)) c ();
endmodule
