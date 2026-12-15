
class A;
    rand int x;
endclass

class B extends A;
endclass

class C extends A;
    function void f(B b);
        if (super < 1) begin end
        if (super == null) begin end
        if (this.super < 1) begin end
        void'(b.randomize() with { super < 1; });
        void'(b.randomize() with { this.super < 1; });
        void'(b.randomize() with { local::super < 1; });
    endfunction
endclass
