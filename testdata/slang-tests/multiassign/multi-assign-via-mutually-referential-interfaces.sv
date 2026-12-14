
interface I;
    int q;
    J j(m.i);

    modport m(output q);
endinterface

interface J(I.m i);
    assign i.j.i.j.i.q = 1;
endinterface

module m;
    I i();
    J j(i);
endmodule
