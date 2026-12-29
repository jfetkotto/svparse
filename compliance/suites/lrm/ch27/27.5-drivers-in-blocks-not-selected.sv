// lrm: 27.5 6.5 9.2.2.2
// expect: pass
// At most one of the blocks that drive v is instantiated in each instance.
module m #(parameter int P = 0) (input logic c, output logic v);
  if (P == 0) begin : a
    assign v = 0;
  end
  if (P == 1) begin : b
    always_comb v = c;
  end
  case (P)
    2: begin : d always_ff @(posedge c) v <= 1; end
    3: begin : e assign v = 1; end
    default: ;
  endcase
endmodule
module top (input logic c, output logic [3:0] a);
  m t (c, a[0]);
  m #(1) u (c, a[1]);
  m #(2) w (c, a[2]);
  m #(3) x (c, a[3]);
endmodule
