
module m;
    logic [2:0] a;
    initial begin
        unique case (a)
            1:;
            2:;
            // No warning for missing default since we assert unique
        endcase

        unique case (a)
            1:;
            2:;
            default; // Warning for default
        endcase
    end
endmodule
