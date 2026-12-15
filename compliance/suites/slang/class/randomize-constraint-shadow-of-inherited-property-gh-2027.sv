
class A;
    rand bit x;
    static bit s;
endclass

class B extends A;
endclass

class C extends A;
    B b;

    task t();
        bit rc;
        // x refers to b.x, but this.x also exists -- warn
        rc = b.randomize() with { x == local::x; };

        // Randomizing ourselves, or a static property -- no warning
        rc = this.randomize() with { x == 1; };
        rc = randomize() with { x == 1; };
        rc = b.randomize() with { s == 1; };
    endtask
endclass
