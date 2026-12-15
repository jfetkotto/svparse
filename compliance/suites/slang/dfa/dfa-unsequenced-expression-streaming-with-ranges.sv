
module m;
    logic [7:0] a[4];
    initial begin
        {>>{a with [2:3]}} = 16'hABCD;
        {>>{a with [0:1], a with [2:3]}} = 32'h0;

        // This should still error.
        {>>{a with [0:1], a with [1:2]}} = 32'h0;
    end
endmodule
