
class A;
    rand int x;
endclass

class C extends A;
    int d;
    function void f();
        void'(super.randomize() with { this.x < 1; });
        void'(super.randomize() with { this.d < 1; });
        void'(this.randomize() with { this.d < 1; this.x < 1; });
    endfunction
endclass
