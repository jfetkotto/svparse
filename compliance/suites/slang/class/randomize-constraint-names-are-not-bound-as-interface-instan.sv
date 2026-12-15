
interface I;
endinterface

class A;
    rand int i;
endclass

module m;
    I i();
    A a;
    int r;
    initial r = a.randomize() with { i == 1; };
endmodule
