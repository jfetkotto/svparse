
module m;
    logic [3:0] a;
    initial begin
        case (a)
            4'b?10:;
            4'bx10:;
            default;
        endcase
        casez (a)
            4'bx10:;
            default;
        endcase
    end
endmodule
