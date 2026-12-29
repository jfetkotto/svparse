// lrm: 12.7.1 10.7 6.5
// expect: error
// kind: semantic
// error-line: 10
// 5 is 1 in two bits, so the loop runs for 1 and 2.
module top;
  logic [3:0] e;
  assign e[1] = 1;
  initial
    for (bit [1:0] i = 5; i < 3; i++) e[i] = 0;
endmodule
