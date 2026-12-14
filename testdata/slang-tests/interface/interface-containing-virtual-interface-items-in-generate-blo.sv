
interface A;
endinterface

interface B;
endinterface

interface C #(bit P);
    if (P) begin: PSET
        virtual A intf;
    end else begin: PUNSET
        virtual B intf;
    end
endinterface

module top;
    C #(1) c();
endmodule
