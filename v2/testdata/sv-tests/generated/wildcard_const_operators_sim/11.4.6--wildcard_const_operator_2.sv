/*
:name: wildcard_const_operator_sim_2
:description: wildcard operator with constant test in simulation
:type: simulation elaboration parsing
:tags: 11.4.6
*/
module top();
logic [3:0] a = 4'bx001;
logic c;
initial begin
    c = a ==? 4'b1001;
    $display(":assert: ('%s' == '%d')", "x", c);
end
endmodule