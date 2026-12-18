
module m;
    logic [3:0] a;
    wire [1:0] b = a[4'bx +: 2];
    wire [1:0] c = a[4'b1z -: 2];
    localparam bit [3:0] P = 4'b1010;
    localparam logic [1:0] Q = P['x +: 2];
    localparam logic [1:0] R = P[1 +: 2];
endmodule
