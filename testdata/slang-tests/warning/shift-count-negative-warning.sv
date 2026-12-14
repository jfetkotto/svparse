
module m;
    logic [7:0] v;
    logic [7:0] r;
    int i;

    initial begin
        r = v << -1;    // warn: negative shift amount
        r = v >> -2;    // warn: negative shift amount
    end
endmodule
