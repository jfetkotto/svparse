
module mh22 (input wire integer p_a, .p_b(s_b), p_c);
    logic [5:0] s_b;
endmodule

module e2 (output .p_b(s_b), p_c);
    logic [5:0] s_b;
endmodule

module e5 (inout wire p_a, .p_b(s_b), p_c);
    wire [5:0] s_b;
endmodule

module e6 (ref .p_b(s_b), p_c);
    logic [5:0] s_b;
endmodule

module top;
    wire integer i;
    wire a, b, c;
    logic l;
    logic [5:0] d;
    wire [5:0] w1, w2;
    mh22 u1(.p_a(i), .p_b(d), .p_c(b));
    e2 u2(.p_b(w1), .p_c(c));
    e5 u3(.p_a(a), .p_b(w2), .p_c(c));
    e6 u4(.p_b(d), .p_c(l));
endmodule
