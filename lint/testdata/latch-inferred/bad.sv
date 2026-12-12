module top (input en, input [1:0] s, input [3:0] a, b, output logic [3:0] q, output logic [3:0] y, output logic z);
  always_comb begin
    if (en) q = a;               // want
  end
  always @* begin
    case (s)
      0: y = a;                  // want
      1: y = b;
    endcase
  end
  always_comb begin
    if (en) z = 1;               // want
    else begin
      if (s[0]) z = 0;
    end
  end
endmodule

// Reported once, for the instance with EN=1, although the one with EN=0 has no
// latch.
module folded_leaf #(parameter bit EN = 1'b0) (input logic a, run, output logic x);
  always_comb begin
    if (run && EN) x = a;        // want
  end
endmodule

module folded_top (input logic a, run, output logic x0, x1);
  folded_leaf #(1'b0) u0 (.a, .run, .x(x0));
  folded_leaf #(1'b1) u1 (.a, .run, .x(x1));
endmodule
