
`define IN_RANGE(x) ((x) >= 0 && (x) < 16)
module m #(parameter int DEPTH = 16, parameter int W = 4);
    logic [W-1:0] addr;
    logic [3:0] a;
    logic c;
    localparam int MAX = 15;

    always_comb begin
        c = addr < DEPTH;
        c = a <= MAX;
        c = DEPTH > 8;
        c = `IN_RANGE(a);
        c = a === 4'bx;
    end

    for (genvar g = 0; g < 4; g++) begin : gen
        logic d;
        always_comb d = g < 8;
    end

    logic e;
    initial begin
        for (int k = 0; k < 4; k++) begin
            e = k < 100;
        end
    end
endmodule
