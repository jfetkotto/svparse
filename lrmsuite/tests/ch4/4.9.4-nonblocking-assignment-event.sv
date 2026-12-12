// lrm: 4.9.4
// expect: pass
// A nonblocking assignment with an intra-assignment delay schedules its update
// in a later time step.
module m (input logic clk);
  logic a, b;
  always @(posedge clk) begin
    a <= b;
    b <= #1 a;
  end
endmodule
