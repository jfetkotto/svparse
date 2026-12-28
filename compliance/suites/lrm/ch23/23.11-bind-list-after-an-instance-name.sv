// lrm: 23.11
// expect: error
// kind: syntax
// error-line: 10
module m; endmodule
module chk; endmodule
module top;
  m a();
endmodule
bind top.a : top.a chk u();
