
module m;
    int r;
    real fr;

    initial begin
        r = 10 / 0;         // warn: integer divide by zero
        r = 10 % 0;         // warn: modulo by zero
        fr = 1.0 / 0.0;     // warn: real divide by zero
    end
endmodule
