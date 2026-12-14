
config cfg1;
    design top;
    instance top.foo use lib1.foo;
endconfig

module top;
    f foo();
endmodule
