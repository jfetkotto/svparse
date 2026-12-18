
typedef enum logic [3:0] {
    A = 3, B = 7, EF = 6
} foo_t;

module top;
    foo_t f = EF;
    m m1(.f(f));
endmodule
