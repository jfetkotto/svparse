// lrm: 9.2.2.4 9.2.2.2
// expect: error
// kind: semantic
// error-line: 9
// The restriction is on "variables on the left-hand side of assignments within" the
// procedure. An if in each is no substitute for a generate construct around it (27.5).
module top #(int N = 0) (input logic clk, c, output logic v);
  always_ff @(posedge clk) if (N) v <= c;
  always_ff @(posedge clk) if (!N) v <= !c;
endmodule
