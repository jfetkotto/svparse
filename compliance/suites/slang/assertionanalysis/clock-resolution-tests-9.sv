
`line 904 "test.sv" 0
module multiclock();
   reg clk, clk1, clk2, clk3;
   reg b0, b1, b2, b3, b4;
   initial clk = 0; always #50 clk = ~clk;
   initial clk1 = 0; always #51 clk1 = ~clk1;

   sequence a1;
      (@(posedge clk1) b1) ##1 (@(posedge clk) b2);
   endsequence // a1

   sequence a2;
      (@(posedge clk1) b1) and (@(posedge clk) b2);
   endsequence // a2

   assert property(a1);
   assert property(a2);
   assert property ((@(posedge clk1) b1) ##1 (@(posedge clk) b2));
   assert property (@(posedge clk1) b1 ##1 @(posedge clk) b2);
   assert property ((@(posedge clk1) b1) and (@(posedge clk) b2));
   assert property (@(posedge clk) b0 ##1 (1 ##1 (@(posedge clk1) b1) and (@(posedge clk) b2)) |=> b3);
   assert property (@(posedge clk) b0 ##1 ((@(posedge clk1) b1) and (@(posedge clk) b2)) |=> b3);
   assert property (@(posedge clk) b0 ##1 ((@(posedge clk1) b1) and (@(posedge clk) b2)));
   assert property ((@(posedge clk1) b1) or (@(posedge clk) b2));
   assert property (##3 (@(posedge clk1) b1) ##1 (@(posedge clk2) b2) ##2 (@(posedge clk3) b3));
   assert property (((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)) until ((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)));
   assert property ( ((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)) |-> ((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)));
   assert property ( @(posedge clk1) b1 until ((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)));
   assert property ( @(posedge clk1) b1 |-> ((@(posedge clk1) b1) ##1 (@(posedge clk2) b2)));
   assert property ( (@(posedge clk) b1) until (@(posedge clk1) b1));
   assert property (sync_accept_on(1) @(posedge clk) b1);
   assert property (accept_on(1) @(posedge clk) b1);
endmodule // multiclock
