
checker chk(sequence s);
    logic cc;
    global clocking g @(cc); endclocking
    cover property (s);
endchecker

checker chk2(sequence s);
    cover property (s);
endchecker

module top;
    logic a;
    chk c(@$global_clock a);
    chk2 c2(@$global_clock a);
endmodule

module top2;
    logic clk, a;
    global clocking gc @(clk); endclocking
    chk2 c3(@$global_clock a);
endmodule
