
class C;
    typedef int T;
endclass

typedef int I;

module m;
    C #() c1;
    C #()::T t;
    C #(1) c2;
    I #() i;
endmodule
