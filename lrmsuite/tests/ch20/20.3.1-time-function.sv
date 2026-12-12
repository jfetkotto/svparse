// lrm: 20.3.1
// expect: pass
`timescale 1ns/1ps
module m;
  time t;
  initial begin
    #5 t = $time;
  end
endmodule
