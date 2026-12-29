// lrm: 23.11 23.4 27.5
// expect: pass
module chk; $error("bound"); endmodule
module leaf; endmodule
module z #(int P);
  bind leaf chk c();
endmodule
module top;
  leaf l();
  module n;
    bind leaf chk d();
  endmodule
  if (0) n u();
  module p(input a);
    bind top.l chk e();
  endmodule
endmodule
