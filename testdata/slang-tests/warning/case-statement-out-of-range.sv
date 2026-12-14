
module m;
    logic [2:0] a;
    initial begin
        casex (a)
            4'b01: ;
            4'b1000: ;
            -1: ;
            4'bx001: ;
            default;
        endcase
        case (4'b1000)
            a: ;
            default;
        endcase
        casez (a)
            4'b?001: ;
            default;
        endcase
    end
endmodule
