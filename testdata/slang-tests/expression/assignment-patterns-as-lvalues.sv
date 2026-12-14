
module m;
    typedef byte U[3];
    function automatic U f1;
        var U A = '{1, 2, 3};
        var byte a, b, c;
        '{a, b, c} = A;
        U'{c, a, b} = '{a+1, b+1, c+1};
        return {a, b, c};
    endfunction

    typedef struct packed { int i; logic j; } V;
    function automatic V f2;
        V v = '{32, 1};
        int i;
        logic j;
        '{i, j} = v;
        return '{i, j};
    endfunction

    typedef struct { real r; string s; } W;
    function automatic W f3;
        W w = '{3.14, "Hello World"};
        real r;
        string s;
        '{r, s} = w;
        return '{r, s};
    endfunction

    localparam U u = f1();
    localparam V v = f2();
    localparam W w = f3();
endmodule
