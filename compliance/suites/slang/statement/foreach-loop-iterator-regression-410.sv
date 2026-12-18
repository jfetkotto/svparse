
module m #(
    int  N,
    int	 VEC[N]
)();
    always_comb begin
        foreach(VEC[i]) begin
            automatic int v = VEC[i];

            $display(i);
        end
    end
endmodule
