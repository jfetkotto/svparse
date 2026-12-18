
module m;
    logic [2:0] a;
    logic b;
    int c, d, e, f, g;
    logic signed [1:0] h;

    always_comb begin
        case (b)
            1'b0: c = 1;
            1'b1: c = 1;
        endcase
    end

    always_comb begin
        casex (a)
            3'b000: d = 1;
            3'b001: d = 1;
            3'b01?: d = 1;
            3'b1??: d = 1;
        endcase
    end

    always_comb begin
        casex (a)
            3'b000: e = 1;
            3'b001: e = 1;
            3'b010: e = 1;
            3'b1??: e = 1;
        endcase
    end

    always_comb begin
        case (b)
            0: f = 1;
        endcase

        case (h)
            -2: g = 1;
            -1: g = 1;
            0:  g = 1;
            1:  g = 1;
        endcase
    end
endmodule
