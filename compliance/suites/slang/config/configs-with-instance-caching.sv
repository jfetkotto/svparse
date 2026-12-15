
config cfg1;
    design top;
    instance top.i2.j.k use L#(.b(3));
endconfig

module I;
    J j();
endmodule

module J;
    K k();
endmodule

module K;
endmodule

module L #(parameter int b);
    if (b == 3) begin : blk
        $warning("b is 3");
    end
endmodule

module top;
    I i1();
    I i2();
endmodule
