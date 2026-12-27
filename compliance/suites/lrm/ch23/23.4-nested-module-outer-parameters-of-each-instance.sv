// lrm: 23.4 23.10
// expect: pass
// The names of the outer module mean those of the outer instance: M is 5 - N in
// each of them, and neither has its default.
module outer #(parameter int N = 1, parameter int M = 1) ();
  localparam int L = N * 10;
  module inner #(parameter int P = N, parameter int Q = L) (input logic [N-1:0] a);
    localparam int K = N;
    wire [N-1:0] w;
    logic v [N];
    if (K + M != 5) $error("a localparam of the nested module");
    if (P + M != 5) $error("a default of the nested module");
    if (Q + M * 10 != 50) $error("a default from a localparam");
    if ($bits(a) + M != 5) $error("a port");
    if ($bits(w) + M != 5) $error("a net");
    if ($size(v) + M != 5) $error("an unpacked dimension");
    for (genvar i = N; i < 5 - M; i++) begin : g
      $error("a generate loop");
    end
  endmodule
  inner u (.a('0));
endmodule
module top;
  outer #(2, 3) a ();
  outer #(.N(3), .M(2)) b ();
endmodule
