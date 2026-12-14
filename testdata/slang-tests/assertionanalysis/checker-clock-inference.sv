
checker check_in_context (logic test_sig,
                          event clk1,
                          event clock = $inferred_clock,
                          logic reset = $inferred_disable);
    property p(logic sig);
        1;
    endproperty

    sequence s;
        @(clk1) 1 and @(clock) 1;
    endsequence

    a1: assert property (@clock disable iff (reset) p(test_sig));
    c1: cover property (@clock !reset throughout !test_sig ##1 test_sig);

    always_comb assert property (s);
endchecker : check_in_context

module m(logic rst);
    wire clk;
    logic a, en;
    wire b = a && en;

    // No context inference
    check_in_context my_check1(.test_sig(b), .clk1(clk), .clock(clk), .reset(rst));

    always @(negedge clk) begin
        a <= 1;
        if (en) begin
            // inferred from context:
            // .clock(negedge clk)
            // .reset(1'b0)
            check_in_context my_check2(a, negedge clk);
        end
        en <= 1;
    end
endmodule : m
