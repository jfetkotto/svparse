
module m;
    typedef union {
        logic [3:0] x;
        logic [7:0] y;
    } union_t;
    union_t u;
    logic [3:0] z;
    always_comb z = u.x;
endmodule
