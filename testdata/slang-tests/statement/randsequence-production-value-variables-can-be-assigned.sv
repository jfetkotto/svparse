
module m;
    int res;
    initial begin
        randsequence()
            A : B C C { B = 3; C[2] += 1; res = B + C[1] + C[2]; };
            int B : { return 1; };
            int C : { return 2; };
        endsequence
    end
endmodule
