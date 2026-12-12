// lrm: A.7
// expect: pass
module m (input a, clk, output y);
  specparam d = 1;
  specify
    (a => y) = d;
    $setup(a, posedge clk, 1);
  endspecify
endmodule
