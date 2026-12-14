
interface I;
    wire [7:0] w;
endinterface

module m(I i, inout wire [7:0] x, inout wire [3:0] y);
    alias i.w = x;
    alias i.w[3:0] = y;
endmodule

module top;
    I i();
    wire [7:0] x;
    wire [3:0] y;
    m u(i, x, y);
endmodule
