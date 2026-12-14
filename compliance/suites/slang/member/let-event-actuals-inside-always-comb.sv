
module m(input logic clk, input logic a);
    logic w, v;
    let ro(x, event e) = $rose(x, @(e));
    always_comb w = ro(a, posedge clk);
    always_comb v = $rose(a, @(posedge clk));
endmodule
