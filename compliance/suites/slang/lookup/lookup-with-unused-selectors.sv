
interface I;
    logic i;
    modport m(input i);
endinterface

module N (I i);
endmodule

module M;
    I i();
    N n(i.m[3]);
endmodule
