
module m;
    n n1();
    o o1();
endmodule

module n;
    wire clk;
    global clocking cb @clk; endclocking

    p p1();
endmodule

module o;
    p p2();
endmodule

module p;
    int i;
    initial begin
        @($global_clock) i++;
    end
endmodule
