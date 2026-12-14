
interface I;
    extern function void foo(int i, real r);
    modport m(export foo);
endinterface

module n(I.m a[3]);
    initial begin
        a[0].foo(42, 3.14);
    end

    I j [3]();

    function void a.foo(int i, real r);
    endfunction

    function void j.foo(int i, real r);
    endfunction
endmodule

module m;
    I i1 [3]();
    n n1(i1);
endmodule
