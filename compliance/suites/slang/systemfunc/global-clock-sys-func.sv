
module m;
    n n1();

    wire clk;
    global clocking cb @clk; endclocking
endmodule

module n;
    int i = $global_clock;
    initial begin
        @($global_clock) i++;
    end
endmodule

module o;
    int i;
    initial begin
        @($global_clock) i++;
    end
endmodule
