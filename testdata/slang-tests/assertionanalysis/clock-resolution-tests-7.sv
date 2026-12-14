
module m2(input clk, enable1, input int a, aa);
   property p_local_var1;
      int lvar1;
      @(posedge clk)
	($rose(enable1), lvar1 = a) |-> ##4 (aa == (lvar1 * lvar1 * lvar1));
   endproperty // p_local_var1

   a_local_var1: assert property(p_local_var1);
endmodule // m2

module m3(input clk1, clk2, a, b);
   sequence s_a;
      @(posedge clk1) $rose(a);
   endsequence // s_a

   sequence s_b;
      @(posedge clk2) $rose(b);
   endsequence // s_b

   property p_match;
      @(posedge clk2) s_a.matched |=> s_b;
   endproperty // p_match

   a_match: assert property(p_match);
endmodule // m3

module m4(input clk);
   reg a;
   default clocking def_clk @(posedge clk);
   endclocking

   property i_l;
      1;
   endproperty

   a_i_l: assert property(i_l);

   property s_l;
      "str";
   endproperty

   property v_l;
       a;
   endproperty

   a_v_l: assert property(v_l);
endmodule // m4

module m5(input clk, clk1, a, b);
   property mult_clock_prop;
      @(posedge clk) a and @(posedge clk1) b;
   endproperty // multi_clock_prop

   always @(clk) assert property (mult_clock_prop); // illegal
   initial @(posedge clk) assert property (mult_clock_prop); // illegal
endmodule // m5
