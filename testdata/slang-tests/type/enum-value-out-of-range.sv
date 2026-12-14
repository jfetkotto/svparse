
module m;
    enum logic[1:0] { a=4, b=1/0} foo1;
    enum bit signed[0:1] { c=2, d=-3} foo2;
    localparam logic [99:0] p1 = 66'b10 << 64;
    localparam logic [99:0] p2 = 66'h3;
    localparam logic [99:0] p3 = 66'hx;
    localparam logic [65:0] p4 = 66'hx;
    localparam logic [9:0] p5 = 10'bz;
    enum logic signed[3:0] { e=p1, f=p2, g=p3, h=p4, i=p5} foo3;
    localparam logic [69:0] p6 = 70'h1;
    enum bit[64:0] {j=p6} foo4;
    enum logic[1:0] {k=0, l='hx, m='bz, n='bx01} foo5;
    enum logic[1:0] {o={30'bx, 2'b01}, p={30'b1x, 2'b01}, q={30'bxz, 2'b01}} foo6;
endmodule
