
interface I;
    int i;
    modport m(input i);
endinterface

module m(I.m a[3][4], I.m b, I c, I d);
    virtual I i = a;
    virtual I.m ii = a;

    virtual I arr1[3][4] = a;
    virtual I.m arr2[3][4] = a;
    virtual I.m arr3[][4] = a;

    virtual I j = a[0][1];
    virtual I.m k = a[0][1];
    virtual I.m l = a.foo;
    virtual I.m n = a[0];

    virtual I o = b;
    virtual I.m p = b;

    virtual I s = c;
    virtual I.m t = c;

    virtual I u = c.m;
    virtual I.m v = c.m;

    virtual I w = d;
    virtual I.m x = d;
endmodule

module top;
    I i [3][4]();
    m m1(i, i[0][0], i[0][0], i[0][0].m);
endmodule
