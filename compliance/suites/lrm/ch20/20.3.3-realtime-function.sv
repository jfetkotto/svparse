// lrm: 20.3.3
// expect: pass
`timescale 1ns/1ps
module m;
  realtime t;
  initial begin
    #1.5 t = $realtime;
  end
endmodule
