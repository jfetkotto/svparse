
config cfg1;
    design top;
    cell foo use m;
    instance top.b2 use m;
endconfig

module m #(parameter int A);
endmodule

module top;
    foo (supply0, pull1) b1();
    baz #3 b2(), b3();
endmodule
