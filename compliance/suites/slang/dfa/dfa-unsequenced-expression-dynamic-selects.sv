
module m;
    struct { logic a, b; } s[2];
    logic d[];
    int i;

    initial begin
        {d[0], d[1]} = 2;
        i = s[i].a++ + s[i].b++;

        // These should still error.
        {d[0], d[0]} = 2;
        i = s[i].a++ + s[i].a++;
    end
endmodule
