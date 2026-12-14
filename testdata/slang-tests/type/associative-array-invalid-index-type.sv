
module m;
    real a[struct { int i; }];

    typedef struct { int i; } t;
    real b[t]; // this is ok

    typedef struct { real r[3][*]; } t2;
    int c[t2]; // invalid

endmodule
