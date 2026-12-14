
class A;
    rand int x;
endclass

class B extends A;
endclass

class C;
    function void f(B b);
        // Valid; 'super' binds to the base class of B.
        void'(b.randomize() with { super.x == 1; });

        if (super.y == 1) begin end
    endfunction
endclass

class D extends A;
    function void f();
        if (super.nope != 1) begin end
    endfunction
endclass

module m;
    int z;
    initial if (super.y === 1) z = 1;
endmodule
