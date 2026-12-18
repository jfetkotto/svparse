
module m;
    int i;
    initial begin
        let a(x) = 1 + x;
        nettype int nt;
        i = a(3);
    end
endmodule
