
module m;
    logic clk, a;
    cover property (@(posedge clk) a) $display("ok"); else $display("x");
endmodule
