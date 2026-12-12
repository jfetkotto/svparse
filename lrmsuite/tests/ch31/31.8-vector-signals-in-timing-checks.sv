// lrm: 31.8
// expect: pass
module m (input [3:0] d, input clk);
  specify
    $setup(d, posedge clk, 1);
    $setup(d[2], posedge clk, 1);
  endspecify
endmodule
