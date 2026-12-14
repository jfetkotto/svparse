
module m;
    real r;
    initial begin
        $swrite(r, "x");
        $sformat(r, "y");
    end
endmodule
