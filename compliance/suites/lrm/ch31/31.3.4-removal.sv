// lrm: 31.3.4 31.3
// expect: pass
// $removal checks the time from the end of a reset to the clock edge.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $removal(posedge rst, posedge clk, 1, ntf);
  endspecify
endmodule
