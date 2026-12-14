
class F;
    randc int x;
    rand int y;
    function int F(int a); return a; endfunction
    function int G(int a); return a; endfunction
    constraint C { y <= F(x); }
    constraint D { x <= G(y); }
endclass

module m;
endmodule
