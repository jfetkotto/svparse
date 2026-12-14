// lrm: 30.4.5
// expect: error
// kind: semantic
// error-line: 7
// A parallel connection requires the same width at both ends.
module m (input [3:0] a, output [1:0] y);
  specify (a => y) = 1; endspecify
endmodule
