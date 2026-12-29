// lrm: 23.11
// expect: error
// kind: syntax
// error-line: 10
module chk; endmodule
module leaf; endmodule
module top;
  leaf l();
endmodule
bind leaf : top.l, ;
