
interface I;
    logic a;
    modport m(output .x(a));
endinterface

module top;
    I i();
endmodule
