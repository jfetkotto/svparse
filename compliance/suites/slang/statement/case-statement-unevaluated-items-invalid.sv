
module m;
    localparam int n = 4;

    logic [3:0] v;
    logic r;
    int k;
    initial begin
        // The selected item is checked as usual.
        case (n)
            4: r = v[4];
            default: r = v[5];
        endcase

        // A non-constant item in front of the matching one
        // means that we don't know which item is selected.
        case (n)
            k: r = v[6];
            4: r = |v[5:4];
            default: ;
        endcase

        // A non-constant item after the matching one doesn't matter.
        case (n)
            4: r = v[3];
            k: r = v[7];
            default: ;
        endcase

        case (k)
            4: r = v[8];
            default: r = v[0];
        endcase
    end
endmodule
