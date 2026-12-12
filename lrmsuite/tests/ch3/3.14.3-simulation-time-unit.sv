// lrm: 3.14.3
// expect: pass
`timescale 1ns/1ps
module a;
  initial #1 $display("a");
endmodule
`timescale 1us/1ns
module b;
  initial #1 $display("b");
endmodule
