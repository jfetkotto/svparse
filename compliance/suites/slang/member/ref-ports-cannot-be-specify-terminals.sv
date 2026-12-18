
interface itf;
    logic c, r;
    wire w, o;
    modport flop (input c, ref r);
    modport flopin (input c, input r);
endinterface

module m1 (itf.flop ch);
    specify
        $setup(ch.r, posedge ch.c, 1);
    endspecify
endmodule

module m2 (itf ch);
    specify
        (ch.w => ch.r) = 1;
        $hold(posedge ch.w, ch.r, 1);
        (ch.w => ch.o) = 1;
    endspecify
endmodule

module m3 (ref logic r, input logic c);
    specify
        $setup(r, posedge c, 1);
    endspecify
endmodule

module m4 (itf.flopin ch);
    specify
        $setup(ch.r, posedge ch.c, 1);
    endspecify
endmodule

module top;
    itf i();
    logic r, c;
    m1 u1(i);
    m2 u2(i);
    m3 u3(r, c);
    m4 u4(i);
endmodule
