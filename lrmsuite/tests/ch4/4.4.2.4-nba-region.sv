// lrm: 4.4.2.4
// expect: pass
// A nonblocking assignment updates its target in the NBA region, after every
// blocking assignment of the time step, so a swap needs no temporary.
module m (input logic clk);
  logic a = 0, b = 1;
  always @(posedge clk) begin
    a <= b;
    b <= a;
  end
endmodule
