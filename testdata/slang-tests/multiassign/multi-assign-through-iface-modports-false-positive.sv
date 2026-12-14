
interface I;
    logic a;
    modport i(input a);
    modport o(output a);
endinterface

module m(I.i incoming, I.o outgoing);
    assign outgoing.a = incoming.a;
endmodule

module top;
    I a(), b(), c();
    m m1(a, b);
    m m2(b, c);
endmodule
