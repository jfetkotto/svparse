
module m;
    int x;
    initial begin
        randsequence (main)
            main : case (x) 1, 2: a; 3, 4: b; 5: c; default: a; endcase;
            a : { };
            b : { };
            c : { };
        endsequence
    end
endmodule
