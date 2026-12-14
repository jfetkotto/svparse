
typedef enum { A } e_t;
nettype e_t nt1;

module p({a, b});
    input nt1 a, b;
endmodule

module top;
    nettype logic signed [5:0] nt2;
    nt2 c;
    p p1({c, c});
endmodule
