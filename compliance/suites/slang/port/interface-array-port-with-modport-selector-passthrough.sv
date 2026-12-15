
interface I;
    logic i;
    modport m(input i);
endinterface

module top;
    I i();

    m m1(i.m);
endmodule

module m (I.m p1);
    n n1(.p1);
endmodule

module n (I.m p1);
endmodule
