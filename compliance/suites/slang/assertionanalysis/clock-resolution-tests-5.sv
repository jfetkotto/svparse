
module c6(input logic clk, clk1, clk2, a, b, c, d, e, f);
   property p;
   logic v = e;
   (@(posedge clk1) (a == v)[*1:$] |-> b)
   and
   (@(posedge clk2) c[*1:$] |-> d == v)
   ;
   endproperty
a1: assert property (@(posedge clk) f |=> p);
endmodule // c6

module c7(input logic mclk, scanclk, d, d1);
   reg q;
   property r1;
      q != d;
   endproperty

   always @(posedge mclk) begin
      q <= d1;
      r1_p1: assert property (r1);
      r1_p2: assert property (@(posedge scanclk)r1);
   end
endmodule // c7

module c8(input logic clock, reset, d, d1);
   int cnt;
   reg q;
   property r2;
      q != d;
   endproperty

   always_ff @(posedge clock iff reset == 0 or posedge reset) begin
      cnt <= reset ? 0 : cnt + 1;
      q <= $past(d1);
      r2_p: assert property (r2);
   end
endmodule // c8

module c9(input logic clock, reset, d, d1);
   int cnt;
   reg q;
   property r3;
      q != d;
   endproperty

   always_ff @(clock iff reset == 0 or posedge reset) begin
      cnt <= reset ? 0 : cnt + 1;
      q <= $past(d1); // no inferred clock
      r3_p: assert property (r3); // no inferred clock
   end
endmodule // c9

module c10(logic a, b, c, d, rst1, clk1, clk2);
    logic rst;
    default clocking @(negedge clk1); endclocking
    default disable iff rst1;
    property p_triggers(start_event, end_event, form, clk = $inferred_clock,
                        rst = $inferred_disable);
        @clk disable iff (rst)
            (start_event ##0 end_event[->1]) |=> form;
    endproperty

    a1: assert property (p_triggers(a, b, c));
    a2: assert property (p_triggers(a, b, c, posedge clk1, 1'b0) );

    always @(posedge clk2 or posedge rst) begin
        if (rst) begin end
        else begin
            a3: assert property (p_triggers(a, b, c));
        end
    end
endmodule // c10
