
interface J;
    typedef enum logic [1:0] { A, B } e_t;
    e_t [2:0] b;
    enum logic [1:0] { C, D } [2:0] c;
    struct packed { e_t x; } s;
    e_t u[2];
    modport m(output .R(b[1:0]), output .S(c), output .T(s), output .U(u[1]));
endinterface

module n(J.m j);
    assign j.R = 0;
    assign j.S = 0;
    assign j.T = 0;
    assign j.U = type(j.U)'(0);
endmodule

module top;
    J j1(), j2();
    n n1(j1), n2(j2);
endmodule
