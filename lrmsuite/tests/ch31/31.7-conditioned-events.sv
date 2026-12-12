// lrm: 31.7
// expect: pass
module m (input d, clk, en);
  specify
    $setup(d, posedge clk &&& en, 1);
    $hold(posedge clk &&& !en, d, 1);
  endspecify
endmodule
