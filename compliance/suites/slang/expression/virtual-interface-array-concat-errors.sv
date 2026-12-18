
interface I;
endinterface

interface J;
endinterface

module m;
    virtual I i[3];
    I i1();
    J i2 [2] ();
    assign i = {i1, i2};
endmodule
