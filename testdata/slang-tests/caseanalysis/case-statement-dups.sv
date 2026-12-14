
module m;
    int i;
    event e;
    initial begin
        case (i)
            1, 2:;
            3, 1:;
            default;
        endcase
        case (e)
            null:;
            null:;
            default;
        endcase
    end
endmodule
