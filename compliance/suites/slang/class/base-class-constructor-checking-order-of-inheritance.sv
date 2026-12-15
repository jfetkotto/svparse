
typedef class A;

class B extends A;
endclass

class Top;
    int i;
endclass

class A extends Top;
    function new();
        B b;
        b.i = 1;
    endfunction
endclass
