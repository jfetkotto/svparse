
module m(input logic a); endmodule
module top;
    logic [7:0] a;
    logic [2:0] i;
    m inst(.a(a[i]));
endmodule
