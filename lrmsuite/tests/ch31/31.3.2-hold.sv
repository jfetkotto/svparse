// lrm: 31.3.2 31.3
// expect: pass
// $hold checks that data stays stable for a time after the clock edge.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $hold(posedge clk, d, 1, ntf);
  endspecify
endmodule
