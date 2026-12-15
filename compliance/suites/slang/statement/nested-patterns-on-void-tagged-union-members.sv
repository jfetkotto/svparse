
module m;
    typedef union tagged { void Invalid; int Valid; } VInt;
    VInt v;
    int y;
    initial begin
        case (v) matches tagged Invalid .x : ; default : ; endcase
        case (v) matches tagged Invalid .* : ; default : ; endcase
        if (v matches tagged Invalid 0) y = 1;
        case (v) matches tagged Invalid : ; tagged Valid .z : y = z; endcase
    end
endmodule
