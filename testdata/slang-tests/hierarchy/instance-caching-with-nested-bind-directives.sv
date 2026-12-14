
module m;
    l l1();
endmodule

module l;
    n n1();
endmodule

module n;
    bind q1.o1 o o1();
endmodule

module o;
endmodule

module p;
    m m2();
endmodule

module q;
    o o1();
endmodule

module top;
    if (1) begin
        m m1();
        q q1();
    end
    if (1) begin
        p p1();
    end
endmodule
