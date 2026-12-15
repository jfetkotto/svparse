// lrm: 8.26.3
// expect: pass
module m;
  interface class I; typedef int myint; localparam int P = 3; endclass
  class C implements I;
    I::myint v;
    int x = I::P;
  endclass
endmodule
