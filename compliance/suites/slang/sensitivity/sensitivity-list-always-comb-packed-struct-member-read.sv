
module m;
    typedef struct packed {
        logic [3:0] hi;
        logic [3:0] lo;
    } packed_t;
    packed_t s;
    logic [3:0] y;
    always_comb y = s.hi;   // only the upper nibble is read
endmodule
