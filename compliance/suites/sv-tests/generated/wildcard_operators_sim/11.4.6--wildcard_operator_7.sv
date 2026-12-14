/*
:name: wildcard_operator_sim_7
:description: wildcard operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.6
*/
module top();
logic [3:0] a = 4'bz001;
logic [3:0] b = 4'b1001;
logic c;
initial begin
    c = a !=? b;
    $display(":assert: ('%s' == '%d')", "x", c);
end
endmodule