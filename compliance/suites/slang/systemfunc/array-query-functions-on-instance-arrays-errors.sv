
interface I;
endinterface

module leaf;
endmodule

module other;
    leaf l[3]();
endmodule

module top;
    I one();
    other o();

    localparam int p1 = $size(one);
    localparam int p2 = $size(o.l);
endmodule
