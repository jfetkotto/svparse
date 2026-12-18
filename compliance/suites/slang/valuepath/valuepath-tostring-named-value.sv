
module m(input logic a); endmodule
module top;
    logic a;
    m inst(.a(a));
endmodule
