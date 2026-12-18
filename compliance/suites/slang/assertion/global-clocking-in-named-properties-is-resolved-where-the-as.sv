
module top1;
    u uu();
endmodule

module u;
    logic clk, a, b;
    global clocking gc @(clk); endclocking
    assert property (lib1.p(a, b));
endmodule

module lib1;
    property p(x, y); @($global_clock) x |=> y; endproperty
endmodule

module top2;
    logic a, b;
    lib2 l();
    assert property (l.p(a, b));
endmodule

module lib2;
    logic clk;
    global clocking gc @(clk); endclocking
    property p(x, y); @($global_clock) x |=> y; endproperty
endmodule
