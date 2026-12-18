
module m;
    initial begin
        automatic logic p;
        assert property (@(posedge p) 1);
    end
endmodule
