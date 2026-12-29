// lrm: 9.2.2.4 11.5.3
// expect: pass
// The loop leaves e[3] and the diagonal of m to the other processes.
module top (input logic c, d);
  logic [3:0] e;
  logic [3:0] m [4];
  always_ff @(posedge c)
    for (int i = 0; i < 4; i++) if (i < 3) e[i] <= e[i+1];
  always_ff @(posedge c) e[3] <= d;
  always_ff @(posedge c)
    for (int i = 0; i < 4; i++)
      for (int j = i; j < 4; j++) if (i != j) m[i][j] <= d;
  always_ff @(posedge c) m[1][1] <= e[0];
endmodule
