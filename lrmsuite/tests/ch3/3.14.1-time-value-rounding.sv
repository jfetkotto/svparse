// lrm: 3.14.1
// expect: pass
`timescale 1ns/1ps
module m;
  logic a;
  initial begin
    #1.5555 a = 1;
    #0.0004 a = 0;
  end
endmodule
