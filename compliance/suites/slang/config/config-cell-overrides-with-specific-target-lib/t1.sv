
config cfg1;
    design top;
    cell lib1.f use #(.A(4));
    cell lib1.f use baz;
    cell top liblist lib1;
endconfig

module baz #(parameter int A);
endmodule

module top;
    f foo();
endmodule
