// lrm: 18.5.9
// expect: pass
module m;
  class C;
    rand bit s;
    rand bit [31:0] d;
    constraint c { s -> d == 0; solve s before d; }
    constraint o { solve s, d before s; }
  endclass
endmodule
