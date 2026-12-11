// lrm: 27.3 27.4 27.5
// expect: pass
module m #(parameter int N = 4, parameter bit EN = 1);
  genvar i, j;
  logic [N-1:0] a, b;
  generate
    for (i = 0; i < N; i = i + 1) begin : g1
      assign b[i] = a[i];
    end
  endgenerate
  for (i = 0; i < N; i++) begin : g2
    wire w;
    for (j = 0; j < 2; j++) begin : inner
      wire x;
    end
  end
  for (genvar k = 0; k < N; k++) begin
    wire anon;
  end
  if (EN) begin : on
    wire w;
  end else begin : off
    wire w;
  end
  if (N > 2) wire z; else wire y;
  case (N)
    1: begin : c1 wire w; end
    2, 3: begin : c23 wire w; end
    default: begin : cd wire w; end
  endcase
  for (genvar k = 0; k < 3; k += 1) wire t;
  for (genvar k = N; k > 0; k--) begin : down end
  for (genvar k = 1; k < 100; k *= 2) begin : pow end
  generate if (EN) begin wire gg; end endgenerate
endmodule
