
module A #(
   int A = 1
) (
   input logic a,
   input logic b,
   output logic c
);
   always_comb begin
       case (1'b1)
          A > 0:  c = a & b;
          A < 0:  c = a | b;
          A == 0: c = a ^ b;
       endcase
   end

   logic d;
   always_comb begin
       case (1'b1)
          A > 0:  d = a & b;
          1'b1:   d = a & b;
          A < 0:  d = a | b;
          A == 0: d = a ^ b;
       endcase
   end
endmodule
