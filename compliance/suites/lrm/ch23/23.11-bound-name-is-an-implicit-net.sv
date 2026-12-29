// lrm: 23.11 6.10
// expect: error
// kind: semantic
// error-line: 12
module chk; endmodule
module m;
  assign c = 1;
endmodule
module top;
  m u();
endmodule
bind top.u chk c();
