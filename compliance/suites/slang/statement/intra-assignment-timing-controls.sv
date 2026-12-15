
module m;
    int j;
    int g;
    initial begin
        j <= #2 2;
        g = @(posedge j[0]) 3;
    end
endmodule
