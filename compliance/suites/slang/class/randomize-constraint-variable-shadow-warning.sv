
class A;
    rand int x;
    rand int y;
endclass

class B;
    function void f();
        A a;
        int y = 5;
        // y refers to A::y here, not the local y -- should warn
        void'(a.randomize() with { x == y; });
        // Using local:: is explicit -- no warning
        void'(a.randomize() with { x == local::y; });
        // x is only in A, no local x -- no warning
        void'(a.randomize() with { x < 10; });
    endfunction
endclass

module m;
    int x;
    A a;
    initial begin
        // x refers to A::x since classScope.find("x") succeeds; local x also exists -- warn
        void'(a.randomize() with { x < 10; });
    end
endmodule
