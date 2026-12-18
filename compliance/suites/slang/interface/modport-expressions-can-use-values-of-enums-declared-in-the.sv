
interface I;
    typedef enum logic [1:0] { A, B } e_t;
    enum logic [1:0] { C, D } c;
    logic [3:0] b;
    modport m(input .x(b[B:0]), input .y(b[D:C]));
endinterface

module top;
    I i();
endmodule
