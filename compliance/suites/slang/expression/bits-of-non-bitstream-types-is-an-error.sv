
module m;
    real r;
    shortreal s;
    struct { int a; real b; } st;
    union { int a; real b; } u1;
    union { int a; bit [18:0] b; } u2;
    int a = $bits(r);
    int b = $bits(s);
    int c = $bits(realtime);
    int d = $bits(st);
    int e = $bits(u1);
    int f = $bits(u2);
endmodule
