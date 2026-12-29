// lrm: 23.11 3.13
// expect: error
// kind: semantic
// error-line: 15
module chk(input int q); endmodule
module a;
  module n;
    int k;
  endmodule
  n x();
endmodule
module top;
  a u();
endmodule
bind n : top.u.x chk c(k);
