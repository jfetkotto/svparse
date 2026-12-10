module top (input logic [2:0] a, output logic o);
  always_comb begin
    unique case (a)
      1: o = 1'b1;
      2: o = 1'b0;
    endcase
    unique0 case (a)
      1: o = 1'b1;
      default: o = 1'b0;
    endcase
    case (a)
      1: o = 1'b1;
      default: o = 1'b0;
    endcase
  end
endmodule
