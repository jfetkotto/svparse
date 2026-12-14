
config cfg1;
    design top;
    instance top.m1 liblist lib1;
    cell next liblist work lib2;
    cell baz liblist lib1;
    cell baz use #(.A(1));
endconfig

module m;
    localparam int J = 9;
endmodule

module next;
    bind top.m1 foo f1();
    bind top.m1 baz baz1();
endmodule

module top;
    mod m1();
    next n1();
endmodule
