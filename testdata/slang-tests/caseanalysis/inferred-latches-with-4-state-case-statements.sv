
module m;
    logic [2:0] a;
    logic b;
    int c, d, e;

    always_comb begin
        case (b)
            0: c = 1;
            1: c = 1;
            1'bx: c = 1;
            1'bz: c = 1;
        endcase
    end

    always_comb begin
        casez (a)
            3'b000: d = 1;
            3'b001: d = 1;
            3'b01?: d = 1;
            3'b0x?: d = 1;
            3'b0z?: d = 1;
            3'b1??: d = 1;
            3'bx??: d = 1;
            3'bz??: d = 1;
        endcase
    end

    always_comb begin
        unique case (b)
            1'b0: e = 1;
            1'b1: e = 1;
        endcase
    end
endmodule
