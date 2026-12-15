
module m;
    parameter p = 2;
    int i, j;
    logic l;
    always_comb begin
        case (p)
            0: begin end
            1: begin end
            2: i = 1;
            default:;
        endcase

        case (l)
            0: j = 1;
            1: j = 2;
            default:;
        endcase
    end
endmodule
