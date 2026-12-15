
class E;
    rand int x, y;
    constraint C { x <= $clog2(y); }
    constraint D { y <= x + 1; }
endclass

module m;
endmodule
