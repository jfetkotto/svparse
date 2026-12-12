// lrm: 31.3.6 31.3
// expect: pass
// $recrem combines $recovery and $removal.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $recrem(posedge rst, posedge clk, 1, 2, ntf);
  endspecify
endmodule
