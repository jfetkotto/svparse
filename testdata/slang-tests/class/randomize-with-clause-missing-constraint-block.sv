
class C;
    rand int x;
endclass

module m;
    C c = new;
    int r;
    initial r = c.randomize() with;
endmodule
