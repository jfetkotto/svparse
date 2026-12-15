
module top;
    int ii[int];
    int bi[bit [3:0]];
    int si[string];
    real rr = 2.0;
    shortreal sr = 1.0;
    int x;
    initial begin
        ii[1.5] = 1;
        x = ii[rr];
        bi[sr] = 1;
        ii[int'(rr)] = 1;
        bi[4'(int'(sr))] = 1;
        si["a"] = 1;
        void'(ii.exists(1.5));
        ii.delete(2.5);
    end
endmodule
