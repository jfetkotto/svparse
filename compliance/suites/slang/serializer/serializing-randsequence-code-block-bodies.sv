
module m;
    int x;
    initial begin
        randsequence(main)
            main : first := 2 { x = x + 2; } | second;
            first : { x = x + 1; };
            second : { x = x + 3; };
        endsequence
    end
endmodule
