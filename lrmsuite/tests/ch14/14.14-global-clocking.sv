// lrm: 14.14
// expect: pass
module m (input logic clk);
  global clocking g @(posedge clk); endclocking
endmodule
