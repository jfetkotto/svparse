
module m;
    logic en, d, q;
    always_latch begin
        if (en)
            q = d;
    end
endmodule
