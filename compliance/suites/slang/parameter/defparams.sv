
module top;
    m m1();
endmodule

module m;
    parameter a = 1;
    parameter b = 2;

    logic [b-1:0] foo;

    defparam m1.a = $bits(foo) + 2;
    defparam m1.b = 4;

    if (a == 6) begin : q
        n #(5) n1();
        defparam n1.foo = 12;
    end
    defparam q.n1.bar.n2.foo = 99;
endmodule

module n #(parameter int foo = 0);
    if (foo > 10) begin : bar
        localparam baz = 6;
        n #(baz) n2();
    end
endmodule
