
`line 1506 "test.sv" 0
module mm_01(input clk, a, b);
   property p_no_clock; a|=> b; endproperty : p_no_clock
   property p_with_one_clock; @(posedge clk) a|=> b; endproperty : p_with_one_clock

   p_no_clock_1: assert property(@(posedge clk)p_no_clock);
   p_with_one_clock_1: assert property(p_with_one_clock);
   p_with_one_clock_1a: assert property(@(posedge clk)p_with_one_clock);
endmodule // mm_01

module mm_02(input clk, a, b);
   property p_no_clock; a|=> b; endproperty : p_no_clock
   property p_with_one_clock; @(posedge clk) a|=> b; endproperty : p_with_one_clock

   always @(posedge clk) begin
      p_no_clock_1: assert property(p_no_clock);
      p_with_one_clock_1: assert property(p_with_one_clock);
   end
endmodule // mm_02

module mm_03(input clk, a, b);
   property p_no_clock; a|=> b; endproperty : p_no_clock
   property p_with_one_clock; @(posedge clk) a|=> b; endproperty : p_with_one_clock

   clocking sys_clk @(posedge clk); endclocking :sys_clk
   default clocking sys_clk;

   p_no_clock_1: assert property(p_no_clock);
   p_with_one_clock_1: assert property(p_with_one_clock);
endmodule // mm_03

module mm_04(input clk, a, b);
   clocking sys_clk @(posedge clk);
      property p_no_clock; a|=> b; endproperty : p_no_clock
   endclocking :sys_clk
endmodule // mm_04

module mm_06(input clk, clk2, a, b);
   sequence s_with_one_ck;
        @(posedge clk) a;
   endsequence // s_with_one_ck

   sequence s_with_one_ck2;
        @(posedge clk2) b;
   endsequence // s_with_one_ck

   clocking sys_clk @(posedge clk);
      property p_ok; not s_with_one_ck; endproperty
      // If a named sequence that defined outside the clocking block is used, its clock,
      // if specified, must be identical to the clocking block's clock
      property p_not_ok; not s_with_one_ck2; endproperty // illegal
   endclocking :sys_clk
endmodule

module mm_08(input clk, clk1, clk2, a, b);
   property pBadMulticlock;
      a ##1 @(posedge clk2)b;
   endproperty // pBadMulticlock

   property pOkMulticlock;
      @(posedge clk1) a ##1 @(posedge clk2)b;
   endproperty // pOkMulticlock

   always @(posedge clk) assert property(pBadMulticlock); // illegal according SV Assertions Handbook
   initial @(posedge clk2) assert property(pBadMulticlock); // illegal according SV Assertions Handbook
   initial @(posedge clk2) assert property(pOkMulticlock);  // VCS ERR
   initial @(posedge clk1) assert property(pOkMulticlock);
   assert property(pBadMulticlock); // illegal // VCS ERR
   ap_multiclock: assert property(pOkMulticlock);
   always @(clk) assert property(pBadMulticlock); // illegal according SV Assertions Hanbook
   initial @(clk) assert property(pOkMulticlock); // illegal according SV Assertions Hanbook
endmodule // mm_08

module mm_09(input seq_top_clk, s_clk1, s_clk2, start, endtop, a1, b1, c2, d2);
   sequence top_seq;
      @(posedge seq_top_clk) start ##1 sub_seq_1 ##1 sub_seq_2 ##1 endtop; // illegal according SV Assertions Hanbook
      // if seq_top_clk <> s_clk1 and seq_top_clk <> s_clk1
   endsequence // top_seq

   sequence sub_seq_1;
      @(posedge s_clk1) a1 ##1 b1;
   endsequence // sub_seq_1

   sequence sub_seq_2;
      @(posedge s_clk2) c2 ##1 d2;
   endsequence // sub_seq_2

   assert property(top_seq);
endmodule // mm_09
