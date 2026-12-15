// lrm: 9.4.1
// expect: pass
`timescale 1ns/1ps
module m;
  int x;
  localparam int D = 3;
  initial begin
    #5 x = 1;
    #D x = 2;
    #(D + 1) x = 3;
    #(1:2:3) x = 4;
    #1.5 x = 5;
    #1.5ns x = 6;
    #0 x = 7;
    #x x = 8;
  end
endmodule
