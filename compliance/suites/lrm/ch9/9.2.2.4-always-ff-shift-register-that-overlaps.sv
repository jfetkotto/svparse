// lrm: 9.2.2.4
// expect: error
// kind: semantic
// error-line: 10
// The loop assigns e[2] too.
module top (input logic c, d);
  logic [3:0] e;
  always_ff @(posedge c)
    for (int i = 0; i < 4; i++) if (i < 3) e[i] <= e[i+1];
  always_ff @(posedge c) e[2] <= d;
endmodule
