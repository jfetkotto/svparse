module top (input logic [7:0] a, input logic [7:0] c, input logic [3:0] n, output logic [7:0] q);
  assign q = a & c;
  assign q = a & 8'hF0;
  assign q = a | 1;
  assign q = {n, n} ^ a;
endmodule
