
module leaf;
    parameter p = 1;
    parameter int q = 1;
    if (!$isunbounded(p)) $error("p not unbounded");
    if (!$isunbounded(q)) $error("q not unbounded");

    logic clk, a, b;
    assert property (@(posedge clk) a |-> ##[1:p] b);
    assert property (@(posedge clk) a |-> ##[1:q] b);
endmodule

module top;
    leaf l ();
    defparam l.p = $;
    defparam l.q = $;
endmodule
