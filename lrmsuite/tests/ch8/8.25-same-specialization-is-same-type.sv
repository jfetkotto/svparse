// lrm: 8.25
// expect: pass
module m;
  class Box #(int N = 1); endclass
  typedef Box #(2) b2_t;
  Box #(2) a;
  b2_t b;
  initial begin a = new; b = a; end
endmodule
