
module m;
    int i[];
    int j[99999999];
    assign i = {<< {j, j, j with [0+:400000000]}};

    int k[$];
    int l[];
    always_comb l = {<< {k with [0+:999999999]}};

    typedef struct { int i[400000000]; logic l[$]; } asdf;
    asdf n [999999][][999999][];
    int o[];
    always {<< {o}} = {<< {n}};

    struct { asdf a[]; int i[400000000]; logic l; } p;
    always {<< {p}} = {<< {o}};

    class C;
        asdf n [999999][][999999][];
    endclass
    C c;
    always {<< {o}} = {<< {c}};

    class D;
        int a[];
        int b[400000000];
    endclass
    D d;
    always {<< {o}} = {<< {d, d, d}};
endmodule

function automatic int func1;
    typedef struct { int a[]; int i[400000000]; logic l; } asdf;
    struct { asdf a[]; bit b; asdf c; } p[];
    int o[] = {1};
    {<< {p}} = {<< {o}};
    return 0;
endfunction

function automatic int func2;
    typedef struct { int a[]; int i[400000000]; logic l; } asdf;
    struct { asdf a[]; bit b; asdf c; } p[];
    int o[] = {1};
    {<< {p}} = o;
    return 0;
endfunction

function automatic int func3(int a, int b);
    int foo[3];
    {<< {foo with [a:b]}} = 5;
endfunction

module n;
    localparam int q = func1();
    localparam int r = func2();
    localparam int s = func3(1, 1000000000);
endmodule
