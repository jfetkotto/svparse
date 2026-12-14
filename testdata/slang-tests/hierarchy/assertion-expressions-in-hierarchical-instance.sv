
interface I; endinterface

module m(I i, input int j);
endmodule

module n;
    wire a, b;
    m m1(a |-> b, a [*3]);
    m m2(a throughout b, 4);
    m m3(a [*3], 4);
endmodule
