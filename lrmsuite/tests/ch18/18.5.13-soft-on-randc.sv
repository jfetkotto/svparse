// lrm: 18.5.13
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; randc bit [3:0] a; constraint c { soft a == 1; } endclass
endmodule
