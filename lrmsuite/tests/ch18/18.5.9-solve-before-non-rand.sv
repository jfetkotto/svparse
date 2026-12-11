// lrm: 18.5.9
// expect: error
// kind: semantic
module m;
  class C;
    int n;
    rand bit s;
    constraint c { solve n before s; }
  endclass
endmodule
