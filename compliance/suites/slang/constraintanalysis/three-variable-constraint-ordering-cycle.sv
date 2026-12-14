
class C;
    rand int x, y, z;
    function int F(int a); return a; endfunction
    constraint C1 { x <= F(y); }
    constraint C2 { y <= F(z); }
    constraint C3 { z <= F(x); }
endclass

module m;
endmodule
