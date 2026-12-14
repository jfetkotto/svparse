
module m;
    localparam int n = 4;

    logic [3:0] v;
    logic r;
    initial begin
        // Nothing matches and there's no default, so every item is unevaluated.
        case (n)
            5: r = v[5];
            6: r = v[6];
        endcase

        // unique / priority don't change which item is selected.
        unique case (n)
            4: r = v[3];
            5: r = v[5];
        endcase

        priority case (n)
            4, 5: r = v[3];
            default: r = v[7];
        endcase
    end
endmodule
