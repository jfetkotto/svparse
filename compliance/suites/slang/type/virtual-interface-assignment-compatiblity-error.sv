
interface A #(parameter A, B);
endinterface

module m;
    virtual A #(1,2) a1;
    virtual A #(3,4) a2;
    initial a1 = a2;
endmodule
