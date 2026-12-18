
interface I;
endinterface

module m(I i[3]);
endmodule

module n;
    I i[8] ();
    m m1(i[1:3]);
endmodule
