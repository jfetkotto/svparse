// lrm: 18.5.9
// expect: error
// kind: semantic
// error-line: 10
// randc variables cannot be named in solve before.
module m;
  class C;
    randc bit [3:0] r;
    rand bit s;
    constraint c { solve r before s; }
  endclass
endmodule
