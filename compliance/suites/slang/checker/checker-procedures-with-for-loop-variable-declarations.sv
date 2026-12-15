
checker c(logic a, event e);
    logic x;
    logic arr[2];
    always_comb for (int i = 0; i < 2; i++) x = a;
    always_ff @e for (int i = 0, j = 1; i < 2; i++) arr[i] <= a;
endchecker

module m;
    logic a, clk;
    c i(a, posedge clk);
endmodule
