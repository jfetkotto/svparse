/*
:name: logical_impl_operator_sim_0
:description: logical implication operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.7
*/
module top();
wire a;
wire b;
wire c;
assign a = 0;
assign b = 0;
assign c = a -> b;
final begin
    $display(":assert: ((%s) == %d)", "((not 0) or 0)", c);
end
endmodule