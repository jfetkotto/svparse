// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 6 12
// The bind in h is there with its instance, so c is bound into top.l twice.
module h; bind leaf chk c(); endmodule
module chk; endmodule
module leaf; endmodule
module top;
  leaf l();
endmodule
bind leaf chk c();
bind top h x();
