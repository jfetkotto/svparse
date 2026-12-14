
class A;
    const int ic;
    const int jc;
    const int kc;
    const int lc;
    int v;
    function new(bit b = 0);
        ic = 1;
        ic = 2;
        if (b) jc = 1;
        else jc = 2;
        kc = 1;
        this.kc = 2;
        lc = 1;
        v = 1;
        v = 2;
    endfunction
endclass

module top;
    A a;
endmodule
