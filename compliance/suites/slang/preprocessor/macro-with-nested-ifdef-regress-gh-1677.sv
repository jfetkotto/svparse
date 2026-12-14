
`define A(define, block) \
    `ifndef define       \
        block            \
    `endif

`define B(define, dst, src) \
    `A(define, dst = src;)

`define C(name, def) \
    `define name``_SET(dst, src)  `B(def, dst, src)

`C(P,Q)

module m;
    initial begin
        `P_SET(a, b)
    end
endmodule
