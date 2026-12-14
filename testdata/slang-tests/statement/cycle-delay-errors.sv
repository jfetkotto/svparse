
module m;
    int i;
    real r;
    initial begin
        ##r i = 1;
        ##1 i = 1;
    end
endmodule
