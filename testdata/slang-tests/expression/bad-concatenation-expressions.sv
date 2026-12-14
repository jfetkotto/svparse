
module m;
    string s;
    int i;
    event e;
    initial begin
        i = {i, e};
        s = {s, e};
        s = {s, i};
    end
endmodule
