
module top;
    logic clk, a, en;
    default clocking @(posedge clk); endclocking

    sequence s; @(posedge $rose(en)) a; endsequence

    a1: assert property (@(posedge $rose(en)) a);
    a2: assert property (s);
    a3: assert property (@(posedge $rose(en, @(posedge clk))) a);
    a4: assert property (a |-> $rose(en));
endmodule
