// lrm: 18.5.1
// expect: error
// kind: semantic
module m;
  class C; rand int a; extern constraint c; endclass
endmodule
