
interface I #(parameter int W = 12);
    logic [W-1:0] data;
endinterface

module m(I i);
    localparam int p1 = $bits(i.data);
    localparam int p2 = $left(i.data);
    localparam int p3 = $size(i.data);
    wire [$bits(i.data)-1:0] w;
endmodule

module top;
    I i();
    m u(i);
endmodule
