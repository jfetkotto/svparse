// lrm: 23.11 23.3.1
// expect: pass
module chk; endmodule
module leaf; endmodule
module top;
  leaf u();
  leaf v[2]();
endmodule
bind $root.top.u chk c();
bind $root.top chk c();
bind leaf : top.v[0], $root.top.v[1] chk d();
