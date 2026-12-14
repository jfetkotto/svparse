
module baz(input q);
endmodule

module foo #(parameter int bar) (input a);
    logic b;
endmodule

module n #(parameter int f);
    wire b;
    logic thing;
endmodule

module m;
    localparam int j = 42;
    n #(j + 5) n1();

    initial m.n1.foo2.b <= 1;

    bind m.n1 foo #(f * 2) foo1(thing), foo2(thing);

    bind n baz bz(.q(b));
endmodule
