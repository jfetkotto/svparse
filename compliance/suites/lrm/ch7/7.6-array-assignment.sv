// lrm: 7.6
// expect: pass
// Fixed-size arrays assign when equivalent; a dynamic array assigns from any
// array of an equivalent element; a fixed-size array takes a dynamic one.
module m;
  int fa [3], fb [3];
  int d [];
  int q [$];
  initial begin
    fa = fb;
    d = fa;
    fb = d;
    q = d;
    d = q;
    fa = q;
  end
endmodule
