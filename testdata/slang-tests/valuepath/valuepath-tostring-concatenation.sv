
module m(input logic [7:0] a); endmodule
module top;
    logic [3:0] a, b;
    m inst(.a({a, b}));
endmodule
