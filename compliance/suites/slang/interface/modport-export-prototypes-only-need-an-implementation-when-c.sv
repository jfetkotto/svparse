
interface I;
    modport t(export task Read(input int x));
endinterface
module mem(I.t p); endmodule
module top;
    I i1();
    I i2();
    mem m(i1);
endmodule
