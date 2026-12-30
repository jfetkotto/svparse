// lrm: 9.2.2.2.2 9.2.2.2 9.2.2.4
// expect: error
// kind: semantic
// error-line: 9
// The restriction is on "variables on the left-hand side of assignments within" the
// procedure, which svparse takes to hold whether they are run or not.
module top #(int N = 0) (input logic clk, c, output logic v);
  always_comb if (N) v = c;
  always_ff @(posedge clk) v <= c;
endmodule
