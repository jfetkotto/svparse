
module m;
    n n1();
    n n2();

    defparam n2.o1.p = 2;
endmodule

module n;
    o o1();
endmodule

module o;
    parameter int p = 1;
    if (p == 2) begin : blk
        $info("Hello");
    end
endmodule
