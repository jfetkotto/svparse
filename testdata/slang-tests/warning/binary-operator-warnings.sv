
module m;
    struct packed { logic a; } a;
    int i;
    int unsigned j;
    real r;

    initial begin
        if (0 == a) begin end
        i = i + j;
        if (i == r) begin end
        if (i < j) begin end
        if (a & j) begin end
    end

    localparam int x = 3;
    localparam real y = 4.1;
    localparam real z = x + y * x;

    localparam int unsigned NUM_PORTS = 3;
    genvar g;
    for (g = 0; g < NUM_PORTS; g++) begin : blk end
endmodule

class C;
    typedef enum int {
        A = 0,
        C = 2,
        E = 4
    } e_t;

    rand bit v[$];

    constraint q {
        v.size() == E;
    }
endclass

module top;
    logic valid;
    logic [7:0] a;
    logic [7:0] b;

    // No warning for sign comparison of genvars.
    for (genvar i = 0; i < 8; i++) begin : blk
        always_comb a[i] = valid && i == b;
    end
endmodule
