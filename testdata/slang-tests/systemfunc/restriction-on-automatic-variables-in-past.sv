
module m;
    initial begin
        automatic int b;
        automatic int c = $past(b, 1, b > 0, @b);
    end
endmodule
