
class A;
    rand int x;
    int v;
    function void f();
        void'(randomize(v, x) with { solve v before x; });
    endfunction
endclass

class B;
    function void f(A a);
        void'(a.randomize(v, x) with { solve v before x; });
        void'(a.randomize(v) with { disable soft v; });
        void'(a.randomize(v, x) with { unique {v, x}; });
    endfunction
endclass
