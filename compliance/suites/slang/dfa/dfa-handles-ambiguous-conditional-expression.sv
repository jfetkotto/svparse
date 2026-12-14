
module m(input l);
    int a;
    always_comb begin
        if (l) begin
            automatic int i = 'x ? (a = 1) : 3;
        end
        else begin
            a = 1;
        end
    end
endmodule
