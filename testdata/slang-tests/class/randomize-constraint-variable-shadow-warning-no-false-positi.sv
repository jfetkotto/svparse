
class A;
    rand int x;
    rand int y;
endclass

class B;
    function void f();
        A a;
        // y is only in A -- no local y, no warning
        void'(a.randomize() with { y < 10; });
    endfunction

    function void g();
        A a;
        int y = 5;
        // 'with(x)' restricts the constraint to x only; y is not resolved in class scope
        void'(a.randomize() with (x) { x < y; });
        void'(a.randomize() with { x < this.y; });
    endfunction
endclass
