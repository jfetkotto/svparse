/*
:name: falling_gclk_function
:description: $falling_gclk test
:tags: 20.13 16.9
:type: simulation elaboration parsing
*/
module top();
logic a, clk;
global clocking @(posedge clk); endclocking
assert property (@(posedge clk) $falling_gclk(a)) else $info;
endmodule