// lrm: 18.5.1
// expect: error
// kind: semantic
module m;
  class C; rand int a; constraint c; endclass
endmodule
