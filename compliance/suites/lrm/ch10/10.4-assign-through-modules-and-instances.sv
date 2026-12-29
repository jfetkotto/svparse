// lrm: 10.4 23.6
// expect: pass
module t;
  int x;
endmodule
module top;
  t u();
  module n;
    int x;
  endmodule
  initial begin
    top.u.x = 1;
    n.x = 2;
    top.n.x <= 3;
  end
endmodule
