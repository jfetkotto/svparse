
interface I;
    int i;
    int j;
    modport m(input i);
endinterface

module m(I.m i[3]);
    int j = i[0].j;
endmodule

module n(I i[3]);
    wire integer j = i[0].j;
endmodule

module o(I.m i[4][3]);
    n n1(i[0]);
endmodule

module p;
    I i [4][3] ();
    m m1(i[0].m), m2(i[2]);
    n n1(i[1].m), n2(i[3]);
    o o1(i);
endmodule
