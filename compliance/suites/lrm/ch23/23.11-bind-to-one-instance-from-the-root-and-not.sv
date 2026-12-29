// lrm: 23.11 23.3.1
// expect: error
// kind: semantic
// error-line: 11
module chk; endmodule
module leaf; endmodule
module top;
  leaf u();
endmodule
bind $root.top.u chk c();
bind top.u chk c();
