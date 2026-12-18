
module top;
    logic [7:0] x, y;
    hard u(.a(x), .b(8'hAB), .c(x + y), .d('{default:'0}));
endmodule
