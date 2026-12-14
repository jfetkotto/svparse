
class A;
    rand int x;
endclass

class B;
    A a;
    function void f();
        void'(a.randomize(x) with { solve local::a before x; });
    endfunction
endclass
