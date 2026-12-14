
interface I #(int foo);
    int baz;
    modport mod(input baz);
endinterface

module m;
    I #(5) i1();
    n n1(i1, i1);
endmodule

module n(x, y);
    I x;

    localparam bar = x.foo;
    wire integer i = y.baz;

    I.mod y;
endmodule
