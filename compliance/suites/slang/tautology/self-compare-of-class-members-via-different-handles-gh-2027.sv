
class A;
    rand bit x;
endclass

class B extends A;
endclass

class C extends A;
    B b;

    function void f();
        bit rc;
        rc = x == this.x;
        rc = b.x == b.x;

        // None of these warn.
        rc = x == b.x;
        rc = b.randomize() with { x == local::x; };
        rc = b.randomize() with { x == local::this.x; };

        rc = b.randomize() with { this.x == x; };
        rc = b.randomize() with { local::x == local::this.x; };
    endfunction
endclass
