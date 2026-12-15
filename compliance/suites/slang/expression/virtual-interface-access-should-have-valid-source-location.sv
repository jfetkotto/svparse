
interface intf;
    int eg;
endinterface

class C;
    virtual intf vex;
endclass

module m (
);
    C c1 = new;
    int a = c1.vex.eg;
endmodule

