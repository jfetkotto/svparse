
interface class A;
    pure virtual function void foo;
endclass

interface class B extends A;
endclass

class C implements B;
    function void foo; endfunction
endclass

class D implements B;
    virtual function void foo(int i); endfunction
endclass

virtual class E implements B;
    pure virtual function void foo;
endclass

class F;
    virtual function void foo; endfunction
endclass

class G extends F implements B;
endclass

class H implements B;
endclass
