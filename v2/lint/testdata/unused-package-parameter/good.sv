package p;
  parameter int A = 1;
  localparam int B = 2;
  localparam int C = B + 1;
  parameter int D = 4;
endpackage
module top;
  import p::A;
  localparam int K = A + p::C;
  logic [p::D-1:0] v;
endmodule
