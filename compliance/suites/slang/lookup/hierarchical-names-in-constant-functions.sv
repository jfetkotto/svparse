
module M;
    localparam int asdf = 10;

    if (1) begin : gen1
    end

    function int foo1;
        return gen1.bar;
    endfunction

    function int foo2;
        return $root.M.asdf;
    endfunction

    localparam int bar = foo1();
    localparam int baz = foo2();

    if (bar == 10) begin : blk1
        localparam int i = 99;
    end

    if (baz == 10) begin : blk2
        localparam int j = 99;
    end

    int legit;
    always_comb legit = foo2();

endmodule
