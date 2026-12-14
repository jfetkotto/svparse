
interface I #(parameter int W = 1);
    localparam type V = virtual I #(W);
endinterface

module m;
    I #(2) i();
    virtual I #(2) a = i, b = a;
    int c = a;
endmodule
