/*
:name: logical_impl_operator_sim_3
:description: logical implication operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.7
*/
module top();
wire a;
wire b;
wire c;
assign a = 1;
assign b = 1;
assign c = a -> b;
final begin
    $display(":assert: ((%s) == %d)", "((not 1) or 1)", c);
end
endmodule