// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 8
module chk; endmodule
module leaf; endmodule
module h;
  bind leaf chk c();
endmodule
module top;
  leaf l();
endmodule
bind top h x(), y();
