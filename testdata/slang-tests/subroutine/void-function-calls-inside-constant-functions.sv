
module m;
    function automatic void inc(int a); endfunction
    function automatic void early(int a);
        if (a != 0) return;
        $error("not reached");
    endfunction
    function automatic int g(int a); return a; endfunction
    function automatic int f(int a);
        inc(a);
        early(1);
        void'(g(a));
        return a + 1;
    endfunction

    localparam int P = f(1);
endmodule
