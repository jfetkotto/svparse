
module c5(input logic a, b, c, clk, clk_n, req1, req2, rst_n);
   property q1;
      $rose(a) |-> ##[1:5] b;
   endproperty

   property q2;
      @(posedge clk) q1;
   endproperty // q2

   property q5;
      @(negedge clk) b[*3] |=> !b;
   endproperty

   property q6;
      q1 and q5;
   endproperty

   a5: assert property (q6); // Illegal
        // illegal: no leading clocking event
   a6: assert property ($fell(c) |=> q6); // Illegal
        // illegal: no leading clocking event

   sequence s2;
      $rose(a) ##[1:5] b;
   endsequence

   c1: assert property (s2); // Illegal
        // illegal: no leading clocking event
   c2: assert property (@(negedge clk) s2);
        // legal: explicit leading clocking event, @(negedge clk)

   sequence s3;
      @(negedge clk) s2;
   endsequence

   c4: assert property (s3 ##1 b); // Illegal
   // illegal: no default, inferred, or explicit leading
   // clocking event and maximal property is not an instance

   sequence seqA;
      req1 ##3 req2;
   endsequence

   property prop;
      @(posedge clk) seqA;
   endproperty

   assert property (prop);

   sequence seqB;
      @(posedge clk) req1 ##3 req2;
   endsequence

   property propB;
      seqB;
   endproperty

   assert property (propB);

   sequence seqC;
      seqB ##3 req2;
   endsequence

   property propC;
      seqC;
   endproperty

   assert property (propC);
   assert property (seqB ##2 req2); // Illegal
   assert property (req2 ##3 seqB); // Illegal
   assert property (seqB);
   assert property (seqB ## 1 seqB); // Illegal
   assert property (seqB ## 1 seqB ##2 a); // Illegal
   assert property (prop or propC); // Illegal
   assert property (prop or prop);
   assert property (@(negedge clk) a ##1 @(posedge clk)b);

   sequence seqX;
      @(negedge clk) a ##1 @(posedge clk_n)b;
   endsequence

   always @(posedge clk, posedge rst_n, negedge clk_n)
     if (rst_n) begin
	    assert property (propC);
     end
     else if (~clk_n) begin
        assert property (seqB ##2 req2);
     end
     else begin
        assert property (req2 ##3 seqB);
        assert property (seqB);
        assert property (seqB ## 1 seqB);
        assert property (seqB ## 1 seqB ##2 a);
        assert property (prop or propC);
        assert property (prop or prop);
        assert property (@(negedge clk) a);
        assert property ($fell(c) |=> q2);
        assert property (seqX);
     end
endmodule // c5
