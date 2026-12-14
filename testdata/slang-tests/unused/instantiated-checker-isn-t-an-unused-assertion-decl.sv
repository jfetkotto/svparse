
checker chk(logic a);
    x: assert #0 (a);
endchecker
module top;
    logic a = 1;
    chk ch(a);
endmodule
