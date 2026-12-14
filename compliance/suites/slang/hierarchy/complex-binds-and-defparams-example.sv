
module n;
endmodule

module o;
    parameter bar = 0;
    p #(bar) p1();
endmodule

module p #(parameter bar);
    if (bar == 1) begin : blk
        bind top q q1();
    end

    defparam o.bar = 1;
endmodule

module q;
    wire w;
    $info("Hello");
endmodule

module r;
    parameter p = 0;
    if (p == 1) begin : blk
        $info("World");
    end
endmodule

module top;
    parameter a = 0;
    if (a == 1) begin: foo
        n n1();
    end

    defparam top.a = 1;
    bind top.foo.n1 o o1();

    assign q1.w = 1;

    if (1) begin : blk
        r r1();
        defparam r1.p = 1;
    end
endmodule
