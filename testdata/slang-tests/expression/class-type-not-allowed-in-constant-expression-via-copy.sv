
class C;
    int x;
endclass

module m;
    function automatic int f(C a);
        C b;
        b = new a;
        return 0;
    endfunction
    C g = new;
    localparam int p = f(g);
endmodule
