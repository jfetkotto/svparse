
interface I; endinterface

module n(z, w);
    localparam P = 2;
    I z[P];
    I w[Q];
    localparam Q = 1;
endmodule

module top;
    I i[2]();
    I j[1]();
    n n1(i, j);
endmodule
