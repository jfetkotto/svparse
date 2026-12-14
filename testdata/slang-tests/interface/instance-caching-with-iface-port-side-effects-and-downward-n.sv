
interface I;
    logic l;
endinterface

module m(I i);
    assign i.l = 1;
endmodule

module o(I i);
    m m1(i);
    int a;
endmodule

module top;
    I i [3]();
    o o1(i[0]), o2(i[1]);

    assign o2.a = 1;
endmodule
