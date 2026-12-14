
module m;
    int i, j;
    assign i = int'(j);

    logic [3:0] k, l;
    assign k = 4'(l);

    logic [7:0] n;
    assign n = type(n)'({k, l});

    // This one isn't useless.
    typedef int DA[];
    localparam p1 = DA'({1, 2, 3});

    // This one is.
    localparam DA p2 = DA'({1, 2, 3});

    // Not useless.
    localparam p3 = DA'(1 ? '{1, 2, 3} : p1);

    // Useless.
    localparam p4 = int'(1 ? 2 : 3);

    // Not useless.
    typedef logic [31:0] data_t;
    logic [31:0] a;
    data_t b;
    assign b = data_t'(a);

    // Not useless.
    localparam width = 32;
    logic [1:0][width-1:0] c;
    for (genvar i = 0; i < 2; i++) begin : blk
        always_comb c[i] = $bits(c[i])'(i);
    end
endmodule

module width_adapter #(parameter int SRC_W = 1, parameter int DST_W = 1) (
    input  logic [SRC_W-1:0] in,
    output logic [DST_W-1:0] out
);
    // Not useless, width depends on a parameter.
    assign out = DST_W'(in);
    assign out = $bits(out)'(in);
endmodule

module top;
    logic [0:0] a, b;
    width_adapter #(.SRC_W(1), .DST_W(1)) u_same(.in(a), .out(b));
endmodule
