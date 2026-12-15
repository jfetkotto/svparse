
module m;
    class C;
        int i;
    endclass

    C c;
    int d[];

    initial
        fork : h
            int d;
        join

    checker e;
        int a = c.i;
        int b = d[0];
        int e[];
        int f = e[0];
        int g = h.d;
    endchecker
endmodule
