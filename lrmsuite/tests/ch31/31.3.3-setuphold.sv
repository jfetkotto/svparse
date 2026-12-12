// lrm: 31.3.3 31.3
// expect: pass
// $setuphold combines $setup and $hold in one check.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $setuphold(posedge clk, d, 1, 2, ntf);
  endspecify
endmodule
