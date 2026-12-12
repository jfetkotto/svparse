module top (input en, input [1:0] s, input [3:0] a, b, output logic [3:0] q, y, w, v, output logic [3:0] bits);
  always_comb begin
    q = 0;
    if (en) q = a;
  end
  always_comb begin
    if (en) y = a; else y = b;
  end
  always @* begin
    case (s)
      0: w = a;
      1: w = b;
      default: w = 0;
    endcase
  end
  always_comb begin
    unique case (s)
      0: v = a;
      1, 2, 3: v = b;
    endcase
  end
  always_comb begin
    logic [3:0] tmp;
    if (en) tmp = a; else tmp = b;
    for (int i = 0; i < 4; i++) bits[i] = tmp[i];
  end
  always_latch if (en) q = a;
endmodule

// EN is 0, so these assignments never run and nothing is left partial; the
// case names every value of a 2-bit selector.
module folded #(parameter bit EN = 1'b0) (input logic a, run, input logic [1:0] sel, output logic x, y, w);
  always_comb begin
    if (EN) x = a;
    if (run && EN) y = a;
  end
  always_comb begin
    case (sel)
      2'd0: w = a;
      2'd1: w = run;
      2'd2: w = 1'b0;
      2'd3: w = 1'b1;
    endcase
  end
endmodule
