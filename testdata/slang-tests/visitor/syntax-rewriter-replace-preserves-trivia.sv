
module test(
    input wire clock,
    input wire reset,
    output reg [3:0] o_signal
);
wire t;
`ifndef SYNTHESIS
initial begin
    $display("hello");
end
`endif
assign t = o_signal[1];

endmodule
