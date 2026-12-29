// lrm: 23.8 23.9
// expect: pass
// The block above is found before the module ram, whose q is an instance.
module fifo; endmodule
module ram;
  fifo q();
endmodule
module drv;
  initial ram.q = 1;
endmodule
module by_block;
  if (1) begin : ram
    logic q;
    drv e();
  end
  drv d();
endmodule
module by_named;
  initial begin : ram
    logic q;
  end
  drv d();
endmodule
module by_nested;
  module ram;
    logic q;
  endmodule
  drv d();
endmodule
