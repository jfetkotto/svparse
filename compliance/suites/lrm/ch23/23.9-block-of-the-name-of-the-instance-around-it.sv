// lrm: 23.8 23.9
// expect: pass
// The block u is found before the instance u that it is in.
module top;
  sub u();
endmodule
module sub;
  initial begin : u
    int x;
    u.x = 1;
  end
endmodule
