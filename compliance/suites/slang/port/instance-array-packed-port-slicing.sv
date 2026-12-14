
module top(output logic [1:0][2:0] d6);
    sub sub6 [2:0] (.d(d6));
endmodule
module sub (output logic [1:0] d);
endmodule
