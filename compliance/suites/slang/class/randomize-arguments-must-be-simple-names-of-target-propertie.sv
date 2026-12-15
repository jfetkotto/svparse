
class A;
    rand int x;
endclass

class B extends A;
    rand int y;
endclass

class C extends A;
    int z;
    function void f(B b, C c, A a);
        void'(b.randomize(local::x));
        void'(c.randomize(local::z));
        void'(b.randomize(this.x));
        void'(b.randomize(z));
        void'(a.randomize(z));
        void'(b.randomize((x)));
        void'(this.randomize((x)));
        void'(this.randomize(local::x));
        void'(this.randomize(this.x));
        void'(randomize(super.x));
    endfunction
endclass
