/*
:name: changed_function
:description: $changed test
:tags: 20.13 16.9
:type: simulation elaboration parsing
*/
module top();
logic a, clk;
assert property (@(posedge clk) $changed(a)) else $info;
endmodule