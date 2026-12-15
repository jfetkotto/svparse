
module m;
    typedef struct { int a; byte b; } s_t;
    s_t s[string];
    int bad[int] = '{default: s["x"]};
endmodule
