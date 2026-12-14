
class B;
    rand int x, y;
    function int F(int a); return a; endfunction
    constraint C { x <= F(y); }
    constraint D { y inside {2, 4, 8}; }
endclass

module m;
endmodule
