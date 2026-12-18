
class A extends Nope;
endclass

class B extends A;
    function void f();
        int x = foo;
        int z = super.baz;
        int w = A::qux;
        A a;
        x = a.quux;
    endfunction
endclass

class C;
    function void g();
        int y = bar;
    endfunction
endclass
