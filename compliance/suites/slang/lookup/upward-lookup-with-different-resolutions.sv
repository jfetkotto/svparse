
module m;
    int i = foo.bar;
endmodule

module n;
    m m1();
    if (1) begin : foo
        int bar;
    end
endmodule

module o;
    m m2();
endmodule
