
interface I;
    logic f;
    logic g;
    parameter int foo = 1;
    typedef int type_t;
    modport m(input f, type_t);
endinterface

module m(I.m i);
    wire a = i.f;
    logic b = i.g;
    logic c = i.foo;
endmodule

module top;
    I i();
    m m1(i);
endmodule
