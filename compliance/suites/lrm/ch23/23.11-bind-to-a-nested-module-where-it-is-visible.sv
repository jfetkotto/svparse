// lrm: 23.11 3.13
// expect: pass
module chk(input int q); endmodule
module a;
  module n;
    int k;
  endmodule
  n x();
  bind n chk c(k);
  module z;
    bind n chk d(k);
  endmodule
endmodule
module top;
  a u();
endmodule
bind top.u.x chk e(k);
