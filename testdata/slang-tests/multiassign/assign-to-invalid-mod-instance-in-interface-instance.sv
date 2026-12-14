
module m;
    int i;
endmodule

interface I;
    m m1();
endinterface

module n(I i);
    assign i.m1.i = 1;
endmodule

module top;
    m m1();

    I i();
    n n1(i);

    I i2();
    n n2(i2);
endmodule
