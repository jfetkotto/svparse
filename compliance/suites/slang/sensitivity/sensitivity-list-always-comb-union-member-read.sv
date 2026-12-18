
module m;
    typedef union packed {
        logic [7:0] bytes;
        struct packed { logic [3:0] hi; logic [3:0] lo; } nibbles;
    } union_t;
    union_t u;
    logic [7:0] y;
    always_comb y = u.bytes;
endmodule
