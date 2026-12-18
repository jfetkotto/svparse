
`line 1326 "test.sv" 0
checker check_01(a, b, c, event clk = $inferred_clock);
    default clocking @clk;
    endclocking
    always_ff @clk begin
        a1: assert property(a);
        a2: assert property(b |=> c);
    end
endchecker : check_01

module m_01(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_01 mycheck(ok, req[i], ack[i]);
	  end
   end
endmodule :m_01

checker check_02(a, b, c, event clk = $inferred_clock);
  always_ff @clk begin
    a1: assert property(a);
    a2: assert property(b |=> c);
  end
endchecker : check_02

module m_02(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_01 mycheck(ok, req[i], ack[i]);
	  end
   end
endmodule :m_02

checker check_03(a, b, c, event clk = $inferred_clock);
    default clocking @clk;
    endclocking
    always_comb begin
        a1: assert property(a);
        a2: assert property(b |=> c);
    end
endchecker : check_03

module m_03(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_03 mycheck(ok, req[i], ack[i]);
	  end
   end
endmodule :m_03

checker check_04(a, b, c, event clk = $inferred_clock);
    always_comb begin
        a1: assert property(a);
        a2: assert property(b |=> c);
    end
endchecker : check_04

module m_04(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_04 mycheck(ok, req[i], ack[i]);
	  end
   end
endmodule :m_04

checker check_05(a, b, c, event clk);
    default clocking @clk;
    endclocking

    always_ff @clk begin
        a1: assert property(a);
        a2: assert property(b |=> c);
    end
endchecker : check_05

module m_05(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_05 mycheck(ok, req[i], ack[i], (posedge clock) );
	  end
   end
endmodule :m_05

module m_06(input e1, e2, reset, output dout);
   logic d1, i1, i2, i3, i4;
   logic e1N;
    always @(posedge((e1|e2)& reset)) begin
        d1 <= i1|i2;
        e1N = ~e1;
        a7: assert property (d1 |=> i3|i4);
    end
endmodule // m_06

module m_07(input e1, e2, reset, output dout);
   logic d1, i1, i2, i3, i4;
   logic e1N;
    always @(posedge(e1|e2)) begin
        d1 <= i1|i2;
        a8_1: assert property (d1 |=> i3|i4);
    end

    always @(posedge(e1|e2) iff reset) begin
        d1 <= i1|i2;
        e1N = ~e1;
        a7: assert property (d1 |=> i3|i4);
    end
endmodule // m_07

module m_08(input e1, e2, reset, output dout);
   reg 	b1, b2;
   sequence a1;
      (@(posedge (e1 | e2)) b1) and (@(posedge (e1 | e2)) b2);
   endsequence // a1

   assert property(a1);

   sequence a2;
      (@(posedge (e1 | e2)) b1) and (@(posedge e1) b2);
   endsequence // a2

   assert property(a2);

   sequence a3;
      (@(posedge (e1 | e2)) b1) and (@(posedge (e1 | e2) iff reset) b2);
   endsequence // a2

   assert property(a3);
endmodule // m_08

checker check_09(a, b, c, d, event clk = $inferred_clock);
    default clocking @(b);
    endclocking
    always_ff @clk begin
        a1: assert property( a and @(posedge b) b);
        a2: assert property(b |=> c);
    end
endchecker : check_09

module m_09(input logic clock, ok, rst, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
	    if (i != 3) begin
	      check_09 mycheck(ok, rst, req[i], ack[i]);
	  end
   end
endmodule : m_09

checker check(a, b, c, event clk = $inferred_clock);
    default clocking @clk;
    endclocking
    always_ff @clk begin
        a1: assert property(a);
        a2: assert property(b |=> c);
    end
endchecker : check

module m_10(input logic clock, ok, logic [7:0] req, ack);
   always @(posedge clock) begin
      for (int i=0;i<8;i++)
           if (i != 3) begin
               check mycheck(ok, req[i], ack[i]);
           end
      end
endmodule :m_10
