
module m1;

    int a;
    function int foo;
        return a;
    endfunction

    logic [3:0] asdf;
    always_comb asdf = asdf[foo():0];
    always_comb asdf = asdf[0+:foo()];
    always_comb asdf = {foo() {32'd1}};
    always_comb asdf = foo()'(1);

endmodule
