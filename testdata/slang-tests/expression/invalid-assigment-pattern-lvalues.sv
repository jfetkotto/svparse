
module m;
    typedef struct { real r; string s; } U;
    function automatic void f1;
        real r;
        string s;
        U'{r:r, s:s} = '{3.14, "Hello World"};
    endfunction

    function automatic void f2;
        int i[];
        int j, k;
        '{j, k} = i;
    endfunction
endmodule
