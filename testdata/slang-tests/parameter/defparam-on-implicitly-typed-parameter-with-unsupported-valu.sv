
module child;
    parameter p = 1;
    parameter q = 1;
    parameter int r = 1;
    localparam int x = p;
endmodule

module top;
    typedef struct { int a; } s_t;
    localparam int arr [2] = '{1, 2};
    localparam s_t s = '{a: 1};

    child c1 ();
    defparam c1.p = arr;
    defparam c1.q = s;
    defparam c1.r = 3;
endmodule
