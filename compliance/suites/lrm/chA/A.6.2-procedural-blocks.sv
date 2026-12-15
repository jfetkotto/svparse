// lrm: A.6.2
// expect: pass
// Procedural blocks: initial, always and its forms, final; and the
// procedural assignment forms.
module m;
  logic v, w, w2, w3, w4, clk;
  initial v = 1;
  always @(v) w = v;
  always_comb w2 = v;
  always_ff @(posedge clk) w3 <= v;
  always_latch if (v) w4 = 1;
  final $display();
  initial begin
    v += 1;
    assign w = 1;
    deassign w;
    force w = 1;
    release w;
  end
endmodule
