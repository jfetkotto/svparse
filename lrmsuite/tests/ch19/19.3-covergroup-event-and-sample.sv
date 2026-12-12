// lrm: 19.3
// expect: error
// kind: semantic
// error-line: 7
// A covergroup has either a clocking event or a sample function, not both.
module m (input logic clk, a);
  covergroup cg @(posedge clk) with function sample (logic x); coverpoint x; endgroup
endmodule
