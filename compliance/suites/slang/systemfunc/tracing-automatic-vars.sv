
module m;
    initial begin
        automatic int i;
        $monitor("%d", i);
        $fstrobe(i, i);
        $dumpvars(0, i);
    end
endmodule
