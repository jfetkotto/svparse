
class A;
    rand int x;
    int v;
    typedef struct { int m; } T;
    function int g();
        return 1;
    endfunction
endclass

class B;
    function void f(A a);
        struct { int f; } u;
        struct { int f; } v;
        struct { int f; } T;
        struct { int f; } g;

        // Not in the class, so found in the local scope.
        void'(a.randomize() with { x < u.f; });

        // These are all errors, even though the local variables would work.
        void'(a.randomize() with { x < v.f; });
        void'(a.randomize() with { x < T.f; });
        void'(a.randomize() with { x < g.f; });
    endfunction
endclass
