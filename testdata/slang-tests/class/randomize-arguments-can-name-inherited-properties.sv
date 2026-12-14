
class A;
    rand int x;
    static int s;
endclass

class P #(type T);
    rand T p;
endclass

class B extends A;
    rand int y;
    function void f();
        void'(randomize(x, y, s));
        void'(this.randomize(x));
    endfunction
endclass

class G extends P #(int);
    function void f(G g);
        void'(randomize(p));
        void'(g.randomize(p));
    endfunction
endclass

class C extends A;
    int z;
    function void f(B b, C c);
        void'(b.randomize(x, y, s));
        void'(c.randomize(x, z));
    endfunction
endclass
