
package p;
    int i;
    class Base;
        typedef int IntT;
        int bar;
        function int baz; return 1; endfunction
    endclass
    class A extends Base;
        rand int j;
        int l[5];
        function int foo; return 1; endfunction
    endclass
endpackage

module m;
    int k, l;
    p::A a;
    initial begin
        a = new;
        k = a.randomize with (j, q, foo) { j < foo() + k; };
        k = a.randomize with { j + local::l < 10; };
        k = a.randomize with (j) { j + l < 10; };
        k = a.randomize with { bar + baz(); };
    end
endmodule

int baz;

class B;
    p::A a;
    int k;
    union { int i; int j; } u;
    function void foo;
        k = a.randomize with { k + this.l < $bits(super.IntT) + $bits(this.super.IntT); };
        k = a.randomize with { k + local::this.l < 10; };
        k = a.randomize with (a.l, 1+k) { 1; };
        k = local::k; // LocalNotAllowed
        k = a.randomize (l, j);
        k = a.randomize (l, j) with (l) { l[0] > 1; };
        k = randomize (k) with { this.k < 10; };
        k = randomize (baz);
        k = randomize (k[0]);
        k = randomize (null);
        k = std::randomize(a, k) with { k < a.j; };
        k = std::randomize(a.j, u) with { k < a.j; }; // NonstandardScopeRandomize, InvalidRandType
        k = std::randomize(u) with { k < a.j; }; // InvalidRandType
        k = std::randomize() with (a, b) { k < a.j; }; // NameListWithScopeRandomize
    endfunction
endclass
