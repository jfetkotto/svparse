// lrm: 14.13
// expect: pass
module m;
  logic clk, d;
  clocking cb @(posedge clk);
    default input #1step output #2;
    input d;
  endclocking
  logic q;
  always @(cb) q = cb.d;
endmodule
