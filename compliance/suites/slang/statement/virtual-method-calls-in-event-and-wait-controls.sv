
class A;
    virtual function int vf(); return 1; endfunction
endclass
class B extends A;
    function int vf(); return 2; endfunction
    function bit nf(); return 1; endfunction
endclass
module m;
    A a;
    B b;
    int x;
    function bit of(output int o); o = 1; return 1; endfunction
    initial @(a.vf());
    initial @(b.vf() or posedge b.nf());
    initial @(b.nf());
    initial wait (b.nf());
    initial wait (a.vf() > 0);
    initial wait (of(x));
endmodule
