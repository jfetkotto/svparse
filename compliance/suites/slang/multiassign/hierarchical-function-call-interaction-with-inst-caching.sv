
module m;
    function foo;
        foo = 1;
    endfunction
endmodule

module top;
    m m1();
    m m2();

    logic a;
    always_comb begin
        a = m2.foo();
    end
endmodule
