
module m(input wire clk);
    clocking cb @(posedge clk);
    endclocking

    module n;
        initial @(cb);
    endmodule

    n n1();
endmodule

module top;
    wire clk;
    m m1(clk);
endmodule
