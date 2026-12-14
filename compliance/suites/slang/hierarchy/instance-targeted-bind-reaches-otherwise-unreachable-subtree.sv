
module leaf #(parameter int p = 0);
    if (p) begin : blk
        $info("Hello");
    end
endmodule

module bound;
    leaf l();
    defparam l.p = 1;
endmodule

module b;
endmodule

module a;
    b b1();
endmodule

module top;
    a a1();
    bind top.a1.b1 bound bound1();
endmodule
