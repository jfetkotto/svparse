// lrm: 9.2.2.4 27.5
// expect: pass
// Only one of the two procedures exists.
module top #(int N = 0) (input logic clk, c, output logic v);
  if (N)  begin : a always_ff @(posedge clk) v <= c;  end
  if (!N) begin : b always_ff @(posedge clk) v <= !c; end
endmodule
