module top (input signed [7:0] s, input [7:0] u, input int i, input logic [3:0] n, output logic [7:0] sum, output int p);
  assign sum = s + u;                  // want
  assign p = i * n;                    // want
endmodule
