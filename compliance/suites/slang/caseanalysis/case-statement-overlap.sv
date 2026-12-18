
module m;
    logic [65:0] a;
    initial begin
        casex (a)
            65'bx1011z:;
            65'b10111:;
            65'b11011:;
            65'b1101x:;
            65'b110?1:;
            default;
        endcase
        casez (a)
            65'bx1111:;
            65'b1x111:;
            65'b1?111:;
            65'b?1111:;
            65'b?0111:;
            default;
        endcase
    end
endmodule
