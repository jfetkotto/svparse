
`define M1 t
`define M2(ARG) foo`__LINE__ = 1; for`M1``ARG = 2;

module m;
    int foo9;
    int fort4K;
    initial begin
        `M2(4K)
    end
endmodule
