
module m;
    real r1, r2;
    shortreal s1, s2;
    int i;
    bit b;
    initial begin
        b = r1 === r2;
        b = s1 !== s2;
        b = r1 === i;
        b = r1 == r2;
        b = r1 != r2;
    end
endmodule
