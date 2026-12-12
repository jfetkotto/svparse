module top (input logic [2:0] a, output logic o);
  always_comb begin
    unique case (a)                    // want
      1: o = 1'b1;
      2: o = 1'b0;
      default: o = 1'b0;
    endcase
    priority casez (a)                 // want
      3'b1??: o = 1'b1;
      default: o = 1'b0;
    endcase
  end
endmodule
