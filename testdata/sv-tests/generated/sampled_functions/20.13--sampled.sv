/*
:name: sampled_function
:description: $sampled test
:tags: 20.13 16.9
:type: simulation elaboration parsing
*/
module top();
logic a, clk;
assert property (@(posedge clk) $sampled(a)) else $info;
endmodule