
module m(input logic [2:0] a); endmodule
module top;
    logic [7:0] a;
    m inst(.a(a[3-:3]));
endmodule
