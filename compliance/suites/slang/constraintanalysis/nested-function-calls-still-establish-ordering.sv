
class G;
    rand int x, y;
    function int F(int a); return a; endfunction
    function int G2(int a); return a; endfunction
    function int H(int a); return a; endfunction
    constraint C1 { x <= F(G2(y)); }
    constraint C2 { y <= H(x); }
endclass

module m;
endmodule
