/*
:name: logical_operator_sim_4
:description: logical operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.7
*/
module top();
wire a;
wire b;
wire c;
assign a = 1;
assign b = 0;
assign c = a && b;
final begin
    $display(":assert: ((%s) == %d)", "1 and 0", c);
end
endmodule