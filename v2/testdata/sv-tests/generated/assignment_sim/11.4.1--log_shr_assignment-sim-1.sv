/*
:name: log_shr_assignment_sim_1
:description: >>= assignment simulation test
:type: simulation elaboration parsing
:tags: 11.4.1
*/
module top();
reg [31:0] a;
wire [31:0] b;
assign b = 32'd4;
final begin
    a = 32'd4;
    a >>= b;
    $display(":assert: (int(%s) == %d)", "4>>4", a);
end
endmodule