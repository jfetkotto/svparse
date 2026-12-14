
module m9(input wire clk, input bit a, input int b, c);
    covergroup p_cg with function sample(bit a, int x);
        coverpoint x;
        cross x, a;
    endgroup : p_cg

    p_cg cg1 = new;

    property p1;
        int x;
        @(posedge clk)(a, x = b) ##1 (c, cg1.sample(a, x));
    endproperty : p1

    c1: cover property (p1);  // legal
endmodule

module c2(input logic a, b, c, clk, clk_n, req1, req2, rst_n);
   sequence seqX;
      @(negedge clk) a ##1 @(posedge clk_n)b;
   endsequence // seqX

   assert property (seqX); // legal
endmodule // c2

module c3(input logic a, b, c, clk, clk_n, req1, req2, rst_n);
   sequence seqX;
      @(negedge clk) a ##1 @(posedge clk_n)b;
   endsequence // seqX

   default clocking posedge_clk @(posedge clk);
   endclocking // posedge_clk

   assert property (seqX); // legal
endmodule // c2

module c4(input logic a, b, c, clk, clk_n, req1, req2, rst_n);
   sequence seqX;
      @(negedge clk) a ##1 @(posedge clk_n)b;
   endsequence // seqX

   // This was illegal in LRM 1800-2005 but was made legal in 1800-2009
   always @(posedge clk) begin
      assert property (seqX); // Illegal
   end
endmodule // c4
