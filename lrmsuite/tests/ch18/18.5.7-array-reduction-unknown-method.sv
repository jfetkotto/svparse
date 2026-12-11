// lrm: 18.5.7.2
// expect: error
// kind: semantic
module m;
  class C; rand int a [4]; constraint c { a.min() with (item) > 0; } endclass
endmodule
