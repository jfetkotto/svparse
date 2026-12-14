
module m;
    wire clk;
    reg a, b;
    always @(posedge clk) begin
        a <= b & $rose(b);
        a <= b & $fell(b, @clk);
        a <= b & $changed(b, @(posedge clk));
        a <= b & $stable(b, @(posedge clk));
        a <= $sampled(b);
        a <= $past(b, , , @(posedge clk));
        a <= $past(b, 5);
        a <= $past(b, 5, a | b);
        a <= $past(b, 0);
        a <= $past_gclk(b);
        a <= $rose(s.matched);
    end

    sequence s;
        int i;
        $past(i) > 0;
    endsequence
endmodule

module n;
    wire clk;
    global clocking @(posedge clk); endclocking

    reg a, b;
    always @(posedge clk) begin
        a <= $changed_gclk(b);
        a <= $changing_gclk(b);
    end

    assert property (@clk $future_gclk(a || $rising_gclk(b)));
endmodule
