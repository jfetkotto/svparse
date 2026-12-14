
module top;
    typedef int unsigned coords_t[4];
    typedef struct { int a; logic [3:0] b; } S;

    localparam coords_t c = '{1, 1, 8, 8};
    localparam S s = '{3, 4'd5};

    localparam bit p1 = c != '{1, 1, 8, 8};
    localparam bit p2 = '{1, 1, 8, 9} == c;
    localparam bit p3 = s === '{a: 3, b: 5};
    localparam bit p4 = '{1, 2} == '{1, 2};
    localparam bit p5 = foo == '{1, 2};
    localparam bit p6 = c == '{1, 2};
endmodule
