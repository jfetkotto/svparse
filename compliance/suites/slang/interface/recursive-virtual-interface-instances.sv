
interface I #(parameter type V = virtual I);
endinterface

interface J #(parameter int W = 1);
    class C;
        virtual J #(.W(W + 1)) v;
    endclass
endinterface

module m;
    I i();
    J j();
endmodule
