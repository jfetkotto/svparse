
module m;
    enum { A = 1, B = A, C = D, D = D, E = foo(), F = bar() } e;
    function foo;
        return A;
    endfunction
    function int bar;
        return F;
    endfunction
endmodule
