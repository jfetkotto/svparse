
class R; endclass
class R2 extends R; endclass
class Other; endclass

interface class A;
    pure virtual function R f();
    pure virtual function R g();
endclass

interface class B extends A;
    pure virtual function R2 f();
endclass

class X implements B;
    virtual function R2 f();
        return null;
    endfunction
    virtual function Other g();
        return null;
    endfunction
endclass
