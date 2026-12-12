// lrm: 31.3.5 31.3
// expect: pass
// $recovery checks the time from a control release to the clock edge.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $recovery(posedge rst, posedge clk, 1, ntf);
  endspecify
endmodule
