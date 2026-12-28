// lrm: 10.4 23.8 23.9
// expect: error
// kind: semantic
// error-line: 9
// The module itself is looked at before the block above its instance.
module fifo; endmodule
module drv;
  fifo q();
  initial drv.q = 1;
endmodule
module soc;
  if (1) begin : drv
    logic q;
  end
  drv d();
endmodule
