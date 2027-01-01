// lrm: 11.3
// expect: error
// kind: semantic
// error-line: 6
module top;
  localparam bit same = 1.5 === 1.5;
endmodule
