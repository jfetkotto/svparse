
module m(input logic clk, input logic [15:0] x, input logic [7:0] y);
    logic [7:0] a [4];
    assign {>>{a with [2:3]}} = x;
    assign a[0] = y;
    assign a[3] = y;

    logic [7:0] b [4];
    always_comb {>>{b with [1 +: 2]}} = x;
    always_comb b[0] = y;

    logic [7:0] c [4];
    always_ff @(posedge clk) {>>{c with [0]}} <= y;
    always_ff @(posedge clk) c[1] <= y;
endmodule
