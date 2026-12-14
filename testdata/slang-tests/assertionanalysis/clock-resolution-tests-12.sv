
module m_s #(parameter int bothedges = 0)
   (input logic  clk);
   if (bothedges) begin :L
     clocking dclk @clk; endclocking
   end
   else begin :L
     clocking dclk @(posedge clk); endclocking
   end

   default clocking dclk @(posedge clk); endclocking

   reg x;
   assert property (x);
endmodule : m_s

module mc_10 (input clk1);
   m_s #(0) seqpot1(clk1);
endmodule // m

module m_s_11 #(parameter int bothedges = 0)
   (input logic  clk);
   if (bothedges) begin :L
     clocking dclk @clk; endclocking
   end
   else begin :L
     default clocking dclk @(posedge clk); endclocking
   end

   reg x;
   assert property (x);
endmodule : m_s_11

module mc_11 (input clk1);
   m_s_11 #(0) seqpot1(clk1);
endmodule // m

module mc_12 (input logic clk2);
   m_s_11 #(1) seqpot2(clk2);
endmodule

module mc_14;
    // Define clock signals
   logic clk1, clk2;
   logic  x, y;

    // Define sequences
    sequence seq1;
        @(posedge clk1) y ##1 @(posedge clk1) x;
    endsequence

    sequence seq2;
        @(posedge clk2) x ##0 @(posedge clk2) y;
    endsequence

    // Define assertions using multi-clocked sequences
    property prop1;
        @(posedge clk1) disable iff(!$rose(clk1, @(posedge clk1))) seq1 |-> seq2;
    endproperty

    property prop2;
        @(posedge clk2) disable iff(!$rose(clk2, @(posedge clk2))) seq2 |-> seq1;
    endproperty

    // Apply assertions to DUT signals
    assert property (prop1);
    assert property (prop2);

    // Generate clock signals
    initial begin
        clk1 = 0;
        clk2 = 0;
        forever #5 clk1 = ~clk1;
        forever #10 clk2 = ~clk2;
    end

    // Add simulation termination condition
    initial #100 $finish;
endmodule // mc_14
