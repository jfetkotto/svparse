/*
:name: logical_operator_sim_2
:description: logical operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.7
*/
module top();
wire a;
wire b;
wire c;
assign a = 0;
assign b = 1;
assign c = a && b;
final begin
    $display(":assert: ((%s) == %d)", "0 and 1", c);
end
endmodule