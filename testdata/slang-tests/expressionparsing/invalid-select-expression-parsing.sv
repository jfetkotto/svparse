
module signal_wrong (input logic [3:0] a,b, output logic [1:0] c);
    assign c = (a & b)[3:2];
endmodule
