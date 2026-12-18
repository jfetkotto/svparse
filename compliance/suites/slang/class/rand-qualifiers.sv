
class A;
    rand int a;
    randc int b[3];
    randc A c;
    rand real r;

    struct { rand int i; randc logic j; } asdf;
endclass

module m;
    struct packed { rand int i; } a;
    union { rand int i; } b;
    struct { rand real i; } c;
endmodule
