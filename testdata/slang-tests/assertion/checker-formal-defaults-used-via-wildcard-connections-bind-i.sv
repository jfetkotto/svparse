
checker chk1(logic a, event e = $inferred_clock);
endchecker

checker chk2(logic x, logic c = x);
endchecker

module m(input clk, a, sig);
    default clocking @(posedge clk); endclocking
    chk1 c1(.*);
    chk2 c2(.x(sig), .*);
endmodule
