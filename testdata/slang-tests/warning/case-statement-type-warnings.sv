
module m;
    enum{A,B,C} e;
    enum{D,E,F} f;
    int unsigned g;
    logic [1:0] h;
    parameter [99:0] P = 999999;
    initial begin
        case (e)
            A, f: ;
            F, 1: ;
            3.14: ;
            default;
        endcase
        case (1)
            g, h: ;
            default;
        endcase
        case (g)
            P: ;
            4'd1:;
        endcase
    end
endmodule
