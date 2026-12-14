
interface I;
    extern task t1;
    extern forkjoin function int f1(int i);

    logic l;
    function void f2; endfunction

    modport m(input l);
    modport o(export f1);
endinterface

module n (I.m m);
    function void n.foo(int i, real r); endfunction
    function void m.foo(int i, real r); endfunction
    function void m.l(int i, real r); endfunction
    function void m.f2(); endfunction
    function void m.f1(); endfunction
endmodule

module p (I.o o);
endmodule

module q (I.o o);
    function int o.f1(int i); endfunction
endmodule

module top;
    I i();
    n n1(i);
    p p1(i);
    q q1(i);

    function int n1.foo(int i); endfunction

    real r;
    function int r.foo(int i); endfunction
endmodule
