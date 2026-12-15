
module m;
    typedef struct packed { int a; int b; } s_t;
    s_t s;
    initial if (s matches '{a: .x, b: .x}) begin end
endmodule
