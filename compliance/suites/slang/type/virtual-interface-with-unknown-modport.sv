
interface I;
    logic x;
    modport mp(input x);
endinterface

module m;
    virtual interface I.bad vif;
endmodule
