
parameter int i = 1;

module m;
    parameter int i = i;
endmodule

int foo;
covergroup cg;
    foo: coverpoint foo;
endgroup
