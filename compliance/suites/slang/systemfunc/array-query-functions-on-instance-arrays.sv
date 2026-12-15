
interface I #(parameter int W = 8);
    logic [W-1:0] data;
endinterface

module leaf;
endmodule

module sink #(parameter int N = 1) (I b[N]);
    localparam int ps = $size(b);
    localparam int pl = $left(b);
endmodule

module top;
    I ports[4]();
    I desc[7:4]();
    defparam desc[4].W = 16;
    leaf l[2:5][3]();
    wire [3:0] y, a, c;
    and g[3:0] (y, a, c);

    sink #(.N($size(desc))) u(.b(desc));

    localparam int l1 = $left(ports);
    localparam int r1 = $right(ports);
    localparam int lo = $low(desc);
    localparam int hi = $high(desc);
    localparam int inc = $increment(desc);
    localparam int d2 = $dimensions(l);
    localparam int u2 = $unpacked_dimensions(l);
    localparam int s1 = $size(l);
    localparam int s2 = $size(l, 2);
    localparam int s3 = $size(l[3]);
    localparam int gl = $left(g);
    localparam logic [31:0] rep = {$size(ports){8'ha5}};
endmodule
