// lrm: 6.20.3
// expect: error
// kind: semantic
// error-line: 8
module child #(type T = int, U = real) ();
endmodule
module m;
  child #(int, 5) c ();
endmodule
