
module m;
    initial begin
        disable fork;
        wait fork;
    end
endmodule
