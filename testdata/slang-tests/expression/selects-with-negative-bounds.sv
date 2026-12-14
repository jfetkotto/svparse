
module foo;
   wire [-1:0] fred;
   assign      fred = 1;

   initial begin
      if (fred[0] !== 1) begin end
      if (fred[-1] !== 0) begin end
   end
endmodule
