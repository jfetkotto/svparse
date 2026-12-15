
module top;
    logic clk, reset, a, b;
    assert property(@(posedge clk) disable iff (reset)
        a |-> {500-$bits($past(b)){1'b0}} != 0);  // illegal

    assert property(@(posedge clk) disable iff (reset)
        {3 - 2{3'b111}} != 0);  // legal

    assert property(@(posedge clk) disable iff (reset)
        {500 - $bits(b){1'b1}} != 0);  // legal
endmodule
