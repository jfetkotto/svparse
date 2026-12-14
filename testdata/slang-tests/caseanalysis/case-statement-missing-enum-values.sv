
module m;
    enum {A,B,C,D,E} e;
    initial begin
        case (e)
            A, B, C, D:;
            default;
        endcase
        case (e)
            A, B, C:;
            default;
        endcase
        case (e)
            A, B:;
            default;
        endcase
        case (e)
            A:;
            default;
        endcase

        case (e)
            A, B, C, D:;
        endcase
        case (e)
            A, B, C:;
        endcase
        case (e)
            A, B:;
        endcase
        case (e)
            A:;
        endcase
    end
endmodule
