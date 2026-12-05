/*
:name: rose_gclk_function
:description: $rose_gclk test
:tags: 20.13 16.9
:type: simulation elaboration parsing
*/
module top();
logic a, clk;
global clocking @(posedge clk); endclocking
assert property (@(posedge clk) $rose_gclk(a)) else $info;
endmodule