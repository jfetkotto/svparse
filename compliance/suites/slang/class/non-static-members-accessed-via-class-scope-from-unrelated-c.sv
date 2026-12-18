
interface class I;
    pure virtual function int f();
endclass

interface class J extends I;
endclass

class Other;
    int x;
    function int g(); return 1; endfunction
endclass

class Base;
    int y;
    virtual function int f(); return 1; endfunction
endclass

class C extends Base implements J;
    virtual function int f(); return I::f(); endfunction
    function int h(); return Other::g(); endfunction
    function int k(); return Other::x; endfunction
    function int l(); return Base::f() + Base::y; endfunction
endclass
