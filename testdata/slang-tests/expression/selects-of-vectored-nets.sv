
module m;
    wire vectored integer i;
    wire j = i[1];
    wire [1:0] k = i[1:0];
endmodule

interface I;
    wire vectored integer i;
endinterface

module n;
    virtual I vif;
    initial begin
        static logic [1:0] l = vif.i[1:0];
    end
endmodule
