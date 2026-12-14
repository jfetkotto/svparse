
module leaf #(parameter int p = 0);
    if (p) begin : blk
        $info("Hello");
    end
endmodule

module b_alt;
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
endmodule

config cfg1;
    design top;
    instance top.a1.b1 use b_alt;
endconfig
