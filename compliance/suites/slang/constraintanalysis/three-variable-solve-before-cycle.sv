
class B;
    rand int x, y, z;
    constraint C { solve x before y; solve y before z; solve z before x; }
endclass

module m;
endmodule
