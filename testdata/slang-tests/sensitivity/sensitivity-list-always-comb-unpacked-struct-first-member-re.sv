
module m;
    typedef struct {
        logic [3:0] a;
        logic [3:0] b;
    } unpacked_t;
    unpacked_t s;
    logic [3:0] y;
    always_comb y = s.a;   // only field 'a' is read
endmodule
