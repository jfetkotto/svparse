
module m #(parameter bit P = 0) (output logic a, output logic b);
    if (P) begin : g
        assign b = 1;
    end
endmodule

module top;
    logic a, b;
    m m1(.a, .b);
endmodule
