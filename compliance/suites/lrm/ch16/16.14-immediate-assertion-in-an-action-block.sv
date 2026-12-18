// lrm: 16.14.1
// expect: pass
// The action_block of a concurrent assertion can contain immediate assertion
// statements, though no concurrent assert, assume or cover.
module m (input clk, a);
  assert property (@(posedge clk) a) assert (a); else assert (!a);
  cover property (@(posedge clk) a) begin assert (a); end
  always @(posedge clk) assert property (a) assert (a);
endmodule
