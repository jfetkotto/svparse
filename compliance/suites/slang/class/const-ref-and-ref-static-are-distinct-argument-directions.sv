
class B;
    virtual function void f1(ref static int a); endfunction
    virtual function void f2(const ref int a); endfunction
    virtual function void f3(const ref int a, b); endfunction
    virtual function void f4(ref int a); endfunction
endclass

class D extends B;
    virtual function void f1(ref int a); endfunction
    virtual function void f2(ref int a); endfunction
    virtual function void f3(const ref int a, b); endfunction
    virtual function void f4(ref int a); endfunction
endclass

interface class I;
    pure virtual function void g(const ref int a);
endclass

class C implements I;
    virtual function void g(ref int a); endfunction
    extern function void h1(const ref int x);
    extern function void h2(ref static int x);
    extern function void h3(const ref int x);
endclass

function void C::h1(ref int x); endfunction
function void C::h2(ref int x); endfunction
function void C::h3(const ref int x); endfunction
