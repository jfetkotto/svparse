
module m;
    logic [3:0] a, b;
    logic [7:0] x;
    logic signed [3:0] sa;
    byte sb;
    int i;
    logic c;

    always_comb begin
        // None of these are tautological.
        c = a + b < 16;
        c = a + b < 31;
        c = a - b < 16;
        c = a * b < 225;
        c = x % 10 == 10;
        c = (x << 4) > 15;
        c = (x >> i) > 15;
        c = -a == 1;
        c = ~a == 32'hFFFFFFF0;
        c = sa == 4'hF;
        c = sb == 8'hFF;
        c = x[3:0] == a;
        c = i < 200;
        c = a > 0;
        c = (a | b) < 15;
        c = $signed(a) < 7;

        // These are.
        c = a * b < 256;
        c = (x >> 4) < 16;
        c = (x % 10) < 256;
        c = (x & a) > 15;
        c = sa < 8;
        c = sa == 5'h1F;
        c = $unsigned(sa) < 16;
        c = (x / 2) < 256;
        c = (a + 0) < 16;
        c = (0 + a) < 16;
    end
endmodule
