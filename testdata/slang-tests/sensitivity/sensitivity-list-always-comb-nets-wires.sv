
module m(input wire a, input wire b, output logic y);
    always_comb begin
        y = a & b;
    end
endmodule
