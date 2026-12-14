
module m(input clk1, clk2, clk3, a);
    sequence s1 (clk);
        @clk a and @(posedge clk2) a;
    endsequence

    sequence s2 (clk);
        @(clk) a and @(posedge clk1 or negedge clk2) a;
    endsequence

    sequence s3 (clk = $inferred_clock);
        @clk a and @(posedge clk2) a;
    endsequence

    always @(posedge clk1) begin
        assert property (s1(posedge clk2));
        assert property (s2(posedge clk1 or negedge clk2));
        assert property (s3); // illegal
    end

    always @(posedge clk2) begin
        assert property (s3); // ok
    end

    initial begin
        assert property (s3); // illegal
    end

    sequence s4(clk = $inferred_clock);
        @(posedge clk2 or (clk3, posedge clk1)) a and @(posedge clk2 or clk3 or clk) a;
    endsequence

    property p1;
        @(posedge clk1) a and s4;
    endproperty
    assert property (@(posedge clk1) sync_accept_on(a) p1); // legal
endmodule
