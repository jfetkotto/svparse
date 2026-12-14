
module m;
    event e = $inferred_clock;
    property p_triggers(bit clk = $inferred_clock, rst = $inferred_disable);
        @clk disable iff (rst) 1;
    endproperty

    property p_triggers2(rst = $inferred_disable() || 0);
        1;
    endproperty

    a1: assert property (p_triggers());

    // Not allowed as let formal defaults [16.14.7].
    let l1(x = $inferred_disable) = x;
    let l2(y = $inferred_clock) = y;
    always @e if (l1()) $display("disabled");
endmodule
