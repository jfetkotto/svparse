
class I;
    rand int x, y;
    rand bit cond;
    function int F(int a, b); return a; endfunction
    constraint C1 { cond -> { (x + y) <= F(y, x); } }
endclass

module m;
endmodule
