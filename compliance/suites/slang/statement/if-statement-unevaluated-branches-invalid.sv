
module m;
    localparam int n = -1;
    localparam logic[1:0] foo = '0;

    int j;
    int baz[];
    initial begin
        if (n >= 0) begin
            j = foo[n];
        end else begin
            j = foo[n];
        end

        if (baz) begin end
    end
endmodule
