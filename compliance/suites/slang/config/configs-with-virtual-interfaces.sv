
config cfg1;
    design top;
    instance top.i use J;
    cell I use J;
endconfig

interface J;
endinterface

module top;
    I i();
    virtual I vi = i;
endmodule
