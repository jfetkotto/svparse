
module m(input logic [3:0] a); endmodule
module top;
    typedef struct packed { logic [3:0] x; logic [3:0] y; } pt;
    pt s;
    m inst(.a(s.x));
endmodule
