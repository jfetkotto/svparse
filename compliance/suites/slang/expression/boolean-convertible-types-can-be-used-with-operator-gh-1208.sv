
module m;
    chandle handle = null;
    always_comb begin
        if (!handle) begin
            $fatal(1, "handle is null");
        end
    end
endmodule
