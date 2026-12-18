
module m(input logic clk, a, b, c);
    global clocking @clk; endclocking

    sequence s;
        bit v;
        (a, v = a) ##1 (b == v)[->1];
    endsequence : s

    // Illegal: a global clocking future sampled value function shall not
    // be used in an assertion containing sequence match items
    a2: assert property (@clk s |=> $future_gclk(c));
endmodule
