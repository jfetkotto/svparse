// lrm: 31.4.5 31.4
// expect: pass
// $period checks the time between edges of one signal.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $period(posedge clk, 10, ntf);
  endspecify
endmodule
