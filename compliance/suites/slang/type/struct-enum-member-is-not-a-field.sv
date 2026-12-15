
module m;
    typedef struct packed { enum logic [1:0] {A,B} i; logic j; } packed_t;
    typedef struct { enum {C,D} i; int j; } unpacked_t;
    typedef union { enum {E,F} i; int j; } union_t;

    localparam string name = $typename(packed_t);

    unpacked_t s;
    union_t u;
    int aa[unpacked_t];
    int r;
    initial begin
        $display("%u", s);
        $display("%u", u);
        r = {>>{u}};
    end
endmodule
