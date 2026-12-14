
module top;
    localparam int NEG = -2;
    localparam real BIAS = 0.25;
    int w = -5;
    initial randsequence()
        A : B := (-1) | B := NEG | B := w | B := 4'hF | B := 0 | C | E;
        B : {};
        C : rand join (2.0) D D | rand join (-0.5) D D | rand join (1) D D;
        E : rand join (0) D D | rand join (BIAS) D D | rand join (w) D D;
        D : {};
    endsequence
endmodule
