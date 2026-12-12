/*
:name: log_shr_operator_sim_1
:description: >> operator test in simulation
:type: simulation elaboration parsing
:tags: 11.4.10
*/
module top();
wire [31:0] a;
wire [31:0] b;
wire [31:0] c;
assign a = 32'd4;
assign b = 32'd4;
assign c = a >> b;
final begin
    $display(":assert: (int(%s) == %d)", "4>>4", c);
end
endmodule