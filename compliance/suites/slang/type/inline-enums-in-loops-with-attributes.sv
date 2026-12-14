
module m;
    int y;
    int a[2];
    initial begin
        (* x = $bits(enum { A }) *) for (int i = 0; i < 1; i++)
            y = $bits(enum { B = $bits(i) }) + int'(B);
        y = int'(A);

        (* x = $bits(enum { C }) *) foreach (a[i])
            y = $bits(enum { D = $bits(i) }) + int'(D);
        y = int'(C);
    end
endmodule
