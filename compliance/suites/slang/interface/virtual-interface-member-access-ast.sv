
interface Iface;
    logic data;
endinterface

module m;
    Iface if1(), if2();
    virtual Iface vif1 = if1, vif2 = if2;

    initial begin
        vif1.data = 1'b1;
        vif2.data = 1'b0;
    end
endmodule
