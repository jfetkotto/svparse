
module m;
    typedef struct { int a; real r; } S;
    S s;
    real r;
    string q;
    int i;
    initial begin
        case (r) matches 1.5 : ; default : ; endcase
        if (q matches "abc") begin end
        case (s) matches '{.*, 1.5} : ; default : ; endcase
        case (i) matches 5 : ; default : ; endcase
        case (s) matches '{5, .*} : ; default : ; endcase
    end
endmodule
