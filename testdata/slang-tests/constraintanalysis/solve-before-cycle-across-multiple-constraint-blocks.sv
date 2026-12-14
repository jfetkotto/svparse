
class D;
    rand int x, y;
    constraint C1 { solve x before y; }
    constraint C2 { solve y before x; }
endclass

module m;
endmodule
