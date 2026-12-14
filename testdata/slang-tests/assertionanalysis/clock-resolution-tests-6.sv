
module c11(logic a, b, c, d, rst1, clk1, clk2);
   logic rst;
   default clocking @(negedge clk1); endclocking
   default disable iff rst1;

   property p_triggers(start_event, end_event, form, clk = $inferred_clock,
		       rst = $inferred_disable);
      @clk disable iff (rst)
	(start_event ##0 end_event[->1]) |=> form;
   endproperty

   property p_multiclock(clkw, clkx = $inferred_clock, clky, w, x, y, z);
      @clkw w ##1 @clkx x |=> @clky y ##1 z;
   endproperty

   a1: assert property (p_triggers(a, b, c));
   a2: assert property (p_triggers(a, b, c, posedge clk1, 1'b0) );

   always @(posedge clk2 or posedge rst) begin
      if (!rst)
      begin
	 a3: assert property (p_triggers(a, b, c));
      end
   end
   a4: assert property(p_multiclock(negedge clk2, , posedge clk1,
				    a, b, c, d) );
endmodule // c11

module c12(input logic clock, reset, d, d1);
   int cnt;
   reg q;
   property r2;
      @(posedge clock)q != d;
   endproperty

   always_ff @(posedge clock iff reset == 0 or posedge reset) begin
      cnt <= reset ? 0 : cnt + 1;
      q <= $past(d1);
      r2_p: assert property (r2);
   end
endmodule // c12

module m(input clk, frame1, irdy1);
   logic trdy[5];
   logic data[10];
   int 	 m1_t1_r;
   logic m1_t1_r_flag;
    property p_m1t1r;
    // master1 reading from target 1
        @(posedge clk)
        $fell (frame1 && irdy1) |-> ##3 ($fell (trdy[1])) ## 3 !data[8];
    endproperty

c_m1t1r: cover property(p_m1t1r)
  begin
     m1_t1_r++;
     if (m1_t1_r == 3) m1_t1_r_flag = 1'b1;
  end
endmodule // m
