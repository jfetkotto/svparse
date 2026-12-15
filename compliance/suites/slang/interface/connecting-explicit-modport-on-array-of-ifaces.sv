
interface I;
    int i;
    modport m(input i);
    modport n(output i);
endinterface

module o #(q) (I i[3]);
    wire integer j = i[0].i;
endmodule

module m #(q) (I.m i[3]);
    wire integer j = i[0].i;
    o #(q) o1(i.n);
endmodule

module n #(q) (I i[3]);
    wire integer j = i[0].i;
    o #(q) o1(i.n);
endmodule

module p;
    I i [3] ();
    m #(3) m1(i.m);
    o #(3) o1(i.m);
    o #(3) o2(i.unknown);
    n #(3) n1(i.m);
endmodule
