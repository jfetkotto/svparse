/*
:name: equality_operator_sim_22
:description: equality operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.5
*/
module top();
wire [7:0] a = 8'b11011001;
wire [7:0] b = 8'b11011001;
wire c;
assign a = 8'b11011001;
assign b = 8'b11011001;
assign c = a !== b;
final begin
    $display(":assert: ('%s' == '%d')", "0", c);
end
endmodule