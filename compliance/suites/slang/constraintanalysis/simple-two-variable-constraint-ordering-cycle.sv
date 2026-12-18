
class B;
    rand int x, y;
    function int F(int a); return a; endfunction
    function int G(int a); return a; endfunction
    constraint C { x <= F(y); }
    constraint D { y <= G(x); }
endclass

module m;
endmodule
