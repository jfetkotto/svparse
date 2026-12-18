
module m;
    initial begin
        string s;
        s = $typename();
        s = $typename(int, int);
    end
endmodule
