
class C;
    rand int x, y, z;
    constraint C { solve x before y; solve x before z; solve y before z; }
endclass

module m;
endmodule
