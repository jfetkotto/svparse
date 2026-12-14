
module m;
    logic a;
    initial begin
        // Dangling else: then-branch is bare if-else.
        if (a)
            if (a)
                $display("A");
            else
                $display("B");

        // No warning: inner if wrapped in begin/end.
        if (a) begin
            if (a)
                $display("A");
            else
                $display("B");
        end
    end
endmodule
