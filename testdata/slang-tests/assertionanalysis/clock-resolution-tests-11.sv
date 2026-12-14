
`line 1034 "test.sv" 0
module mc_05(input logic a, b, clk1, clk2);
a1: assert property(@(posedge clk1) a |->(@(posedge clk2) a) until (@(posedge clk2) b));
a2: assert property(@(posedge clk1) a |-> @(posedge clk2) a[*] ##1 b);
endmodule

module mc_06;
   bit clk;
   logic a, b;
   let x = $past(a && b);
   let y = $past(a && b, , ,@(posedge clk));

   always_comb begin
      a1: assert #0 (x);
      a2: assert #0 (y);
   end

   a3: assert property(@(posedge clk) a |-> x);
   a4: assert property(@(posedge clk) a |-> y);
endmodule

module mc_07;
   bit clk;
   default clocking PCLK @(posedge clk);
   endclocking

   logic a, b;
   let x = $past(a && b);
   let y = $past(a && b, , ,@(posedge clk));

   always_comb begin
      a1: assert #0 (x);
      a2: assert #0 (y);
   end

   a3: assert property(@(posedge clk) a |-> x);
   a4: assert property(@(posedge clk) a |-> y);
endmodule

module m_seqprotocol #(parameter int bothedges = 0,
		       parameter type dataType = logic)
   (input logic start, complete, clk, reset,
    dataType dataIn, dataOut);

   if (bothedges) begin :L
      default clocking dclk @clk; endclocking
   end
   else begin :L
      default clocking dclk @(posedge clk); endclocking
   end

   default disable iff reset;

   property match(x, y);
      x |=> !x until_with y;
   endproperty : match

   var type(dataIn) last_dataIn;
   always @L.dclk
     if ($sampled(start))last_dataIn <= $sampled(dataIn);
   a_initial_no_complete:
     assert property ($fell(reset) |-> !complete until_with start);
      a_seq_data_check: assert property (
					 complete |-> dataOut == last_dataIn);
      a_no_start: assert property (match(start, complete));
      a_no_complete: assert property (match(complete, start));
endmodule : m_seqprotocol

module mc_08 (input logic start2, complete2, clk2, reset2,
    int dataIn2, dataOut2);
   m_seqprotocol #(0, int) seqpot1(start2, complete2, clk2, reset2, dataIn2, dataOut2);
endmodule // m

module mc_09 (input logic start2, complete2, clk2, reset2,
    int dataIn2, dataOut2);
   m_seqprotocol #(1, int) seqpot2(start2, complete2, clk2, reset2, dataIn2, dataOut2);
endmodule
