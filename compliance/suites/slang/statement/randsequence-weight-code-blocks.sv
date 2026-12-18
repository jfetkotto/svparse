
module m;
    int x;
    initial begin
        randsequence (A)
            A : B C := 1 { x++; };
            B : { x += 10; };
            C : { x += 100; };
        endsequence

        randsequence (A)
            A : rand join := 1 {};
        endsequence
    end
endmodule
