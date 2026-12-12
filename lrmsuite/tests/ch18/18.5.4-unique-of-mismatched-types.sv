// lrm: 18.5.4
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C;
    rand bit [3:0] a;
    rand real r;
    constraint u { unique {a, r}; }
  endclass
endmodule
