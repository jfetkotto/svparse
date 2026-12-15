
module m;
    logic c, d, z;
    always @* begin
        z = c;
        assert (d);
    end
endmodule
