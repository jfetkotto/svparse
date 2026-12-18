
module m;
    typedef struct {
        logic [3:0] a;
        logic [3:0] b;
    } unpacked_t;
    unpacked_t s;
    logic [7:0] y;
    always_comb y = {s.b, s.a};
endmodule
