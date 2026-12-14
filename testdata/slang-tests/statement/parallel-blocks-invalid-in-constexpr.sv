
module m;
    function int foo;
        automatic int i = 0;
        fork : asdf
            i += 2;
        join_none
        return i;
    endfunction

    localparam int bar = foo();
endmodule
