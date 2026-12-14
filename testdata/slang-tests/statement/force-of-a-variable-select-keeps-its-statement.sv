
module m;
    logic [7:0] v;
    initial begin
        force v[3] = 1'b1;
        release v[3];
    end
endmodule
