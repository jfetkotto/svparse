
module m;
    int i;
    initial begin
        #{1,2} i = 1;
        ##{1,2} i = 1;
    end
endmodule
