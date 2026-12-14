
class C;
    typedef int T;
endclass

module m;
    C c = new;
    int x;
    initial x = c.T;
endmodule
