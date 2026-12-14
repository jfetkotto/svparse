
config cfg1;
    design top;
    cell f use cfg2 : config;
    instance top.foo.q use l;
endconfig

config cfg2;
    design bar;
endconfig

module bar;
endmodule

module top;
    f foo();
endmodule
