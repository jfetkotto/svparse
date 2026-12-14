
module m;
    function int foo;
        struct { enum {A,B} i; } asdf;
        asdf.i = asdf.B;
        return asdf.i;
    endfunction

    localparam int bar = foo();
endmodule
