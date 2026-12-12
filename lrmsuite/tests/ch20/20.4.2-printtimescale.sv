// lrm: 20.4.2
// expect: pass
`timescale 1ns/1ps
module m;
  initial begin
    $printtimescale;
    $printtimescale(m);
  end
endmodule
