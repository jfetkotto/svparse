
interface J;
    parameter q = 1;
endinterface

interface I;
    J j();
endinterface

interface K;
endinterface

module m;
    I i1();
    I i2();

    virtual I vi1 = i1;
    virtual I vi2 = i2;

    defparam i1.j.q = 2;
    bind i2.j K k();
endmodule
