
module m(input logic a); endmodule
module top;
    logic [7:0] a;
    m inst(.a(a[2]));
endmodule
