
module top;
    module inner; int x; endmodule
    if (1) begin : g inner i(); end
endmodule

module top2;
    module inner2; int x; endmodule
    module other; inner2 i(); endmodule
    module solo; int y; endmodule
endmodule
