
class D;
    rand int x, y, z;
    function int F(int a); return a; endfunction
    function int G(int a); return a; endfunction
    constraint C1 { x <= F(y); }
    constraint C2 { x <= G(z); }
    constraint C3 { y == F(z); }
endclass

module m;
endmodule
