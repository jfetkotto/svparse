
module top;
    program p #(parameter int D = 3);
        int x;
    endprogram
    module m #(parameter int W = 4, parameter type T = byte) ();
        T y;
    endmodule
    module n #(parameter int K);
        int z;
    endmodule
    defparam p.D = 5;
endmodule
