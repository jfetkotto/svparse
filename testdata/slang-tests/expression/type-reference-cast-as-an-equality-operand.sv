
module m;
    localparam logic [0:1] a = 2'b00, b = 2'b01;
    localparam bit p1 = type(logic [0:3])'({a, b}) == 1;
    localparam bit p2 = type(logic [0:3])'({a, b}) !== 4'd2;
    localparam bit p3 = type(a) == type(logic [0:1]);
endmodule
