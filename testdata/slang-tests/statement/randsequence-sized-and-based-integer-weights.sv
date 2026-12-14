
module m;
    int x;
    initial begin
        randsequence ()
            A : B := 3'd2 | C := 'h3 { x = 1; } | D := 4'b0101 | E := 5;
            B : { };
            C : { };
            D : { };
            E : { };
        endsequence
    end
endmodule
