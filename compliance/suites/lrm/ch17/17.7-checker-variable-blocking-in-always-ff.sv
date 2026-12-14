// lrm: 17.7.1
// expect: error
// kind: semantic
// error-line: 8
// A checker variable is assigned by nonblocking assignment in always_ff.
checker c (logic clk, a);
  bit v;
  always_ff @(posedge clk) v = a;
endchecker
module top; logic clk, a; c u(clk, a); endmodule
