
module mc_01(input clk, clk1, clk2);
   reg a, b, c, d, e, f;
   property mult_p8;
      @(posedge clk) a ##1 b |->
	if (c)
	  (1 |=> @(posedge clk1) d)
	  else
	    e ##1 @(posedge clk2) f ;
   endproperty // mult_p8

   assert property (mult_p8);
endmodule // mc_01

module mc_02;
   string a;
   logic  b;
   int 	  c,d,e;
   default clocking posedge_b @(posedge b);
   endclocking // posedge_b

   assert property (always b and c);
   assert property ((always b) and @(negedge b)c);
endmodule

module mc_03;
   string a;
   logic  b;
   int 	  c,d,e;
   restrict property (@(posedge b) case (b) 1, 2, 3: @(negedge b)1 ##1 b; 4: a and b; default: 1 |-> b; endcase);
   cover property (case (b) 1, 2, 3: @(negedge b)1 ##1 b; 4: a and b; default: 1 |-> b; endcase);
   assume property (if (b) a ##1 c else  @(negedge b) d ##1 e);
endmodule

module mc_04;
   logic clk;
   logic reset;
   logic req;
   logic ack;
   logic grant;

   assert property ( @(posedge clk) disable iff( reset)
                  !req ##1 req[*1:$] ##1 !req
                  |->
                  !ack[*1:$] ##1 ack[*1:$] ##1 !ack );

   assert property ( @(posedge clk) disable iff (reset)
                  $rose(req) |=> ack[*0:$] ##1 grant );
endmodule

module decl_in_clocking_block (input logic a, b, c, clk);
   clocking PCLK @(posedge clk);
      property p3;
	    a |=> p4;
      endproperty
   endclocking

   property p4;
      b until c;
   endproperty

   a19: assert property(PCLK.p3);
endmodule
