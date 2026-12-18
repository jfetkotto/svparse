
class A;
    rand int x;
    rand int y;
endclass

class B;
    int x;
    function void f(A a);
        int y;
        void'(a.randomize(x, y));
        void'(a.randomize(x) with { y < 1; });
    endfunction
endclass
