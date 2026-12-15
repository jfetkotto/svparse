
module m;
    int i;
    event e;
    initial begin
        i += #1 1;
        i -= @(e) 1;
        i <<= repeat (2) @(e) 1;
        i = #1 1;
        i <= @(e) 1;
    end
endmodule
