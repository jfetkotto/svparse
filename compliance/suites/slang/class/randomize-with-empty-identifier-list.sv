
class A;
    rand int x;
    rand int y;
endclass

class B;
    function void f(A a);
        int x;
        void'(a.randomize() with () { x < 1; });
        void'(a.randomize() with () { y < 1; });
    endfunction
endclass
