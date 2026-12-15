// lrm: 8.25
// expect: pass
module m;
  class Box #(type T, int N); T v [N]; endclass
  Box #(int, 4) a;
endmodule
