// lrm: 31.4.1 31.4
// expect: pass
// $skew checks the time between two signals' edges.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $skew(posedge clk, posedge rst, 1, ntf);
  endspecify
endmodule
