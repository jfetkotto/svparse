
interface I;
    extern forkjoin task Read(input int x);
    extern forkjoin task Write(input int x);
    modport t(export Read);
    modport w(export Write);
endinterface

module m1(interface a);
endmodule

module m2(I a);
endmodule

module m3(interface a);
    task a.Read(input int x);
    endtask
endmodule

module m4(interface a);
endmodule

module m5(I.w a);
    task a.Write(input int x);
    endtask
endmodule

module top;
    I i1();
    I i2();
    m1 u1(i1.t);
    m2 u2(i1.t);
    m3 u3(i1.t);
    m4 u4(i2.w);
    m5 u5(i2.w);
endmodule
