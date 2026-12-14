
module m(input logic [7:0] a [3:0], input logic [7:0] b [0:3], input logic [7:0] c);
    logic [7:0] d [3:0];
    assign d[3:1] = a[3:1];
    assign d[1] = c;

    logic [7:0] e [0:3];
    assign e[1:3] = b[1:3];
    assign e[3] = c;
endmodule
