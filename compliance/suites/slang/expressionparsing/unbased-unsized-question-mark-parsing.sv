
module bug(input logic [1:0] a, input logic s, output logic [1:0]y);
    assign y = s? a: '?;
endmodule
