
`line 1212 "test.sv" 0
property p_inferred_disable(x, y,
			    event ck = $inferred_clock,
			    logic rst = $inferred_disable);
   disable iff (rst) @ck x |=> y;
endproperty

module m_inferred_disable(logic reset, a, b, clk);
   default disable iff reset;
   default clocking @(posedge clk);
   endclocking

   a_inferred_disable: assert property(p_inferred_disable(a, b))
     else $error("FAIL");
endmodule

module mc_15(input clk, en, output dout);
   logic d1, i1, i2, i3, i4;
    always @(posedge clk iff en) begin
        d1 <= i1|i2;
        a4: assert property (d1 |=> i3|i4);
    end
endmodule // mc_15

module mc_16(input clk, en, output dout);
   logic d1, i1, i2, i3, i4;
    always @(clk) begin
        d1 <= i1|i2;
        a4: assert property (d1 |=> i3|i4);
    end
endmodule // mc_16

module m_ss #(parameter int bothedges = 1)
   (input logic  clk);
   if (bothedges) begin :L
   end
   else begin :L
      default clocking dclk @(posedge clk); endclocking
   end

   reg x;
   assert property (x);
endmodule : m_ss

module m_s_17 #(parameter int bothedges = 1)
   (input logic  clk);
   if (bothedges) begin :L
   end
   else begin :L
      default clocking dclk @(posedge clk); endclocking
   end

   reg x;
   assert property (x);
endmodule : m_s_17

module mc_17 (input clk1);
   m_s_17 #(0) seqpot1(clk1);
   m_s_17 #(1) seqpot2(clk2);
endmodule // mc_17

module m_s_18 #(parameter int bothedges = 1)
   (input logic  clk);

   if (bothedges) begin :L
   end
   else begin :L
      default clocking dclk @(posedge clk); endclocking
   end

   reg x;
   assert property (x);
endmodule : m_s_18

module mc_18 (input clk1);
   m_s_18 #(0) seqpot1(clk1);
endmodule // mc_18

module mc_20(input e1, e2, reset, output dout);
   logic d1, i1, i2, i3, i4;
   logic e1N;
   logic sL, sL1, egL;
   always @(posedge e1) begin
      d1 <= i1|i2 ;
      @(posedge e2) egL <= sL & sL1;
      a11: assert property (d1 |=> i3|i4);
   end
endmodule // mc_20

module mc_21(input e1, e2, reset, output dout);
   logic d1, i1, i2, i3, i4;
   always @(posedge e1) begin
      d1 <= i1|i2 ;
      #6;
      a12: assert property (d1 |=> i3|i4);
   end
endmodule // mc_21
