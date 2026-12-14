
interface I(I i);
endinterface

module m;
    I i(.i(m.i));
endmodule
