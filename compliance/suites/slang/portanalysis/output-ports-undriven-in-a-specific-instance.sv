
module testing #(parameter COND_A = 0) (output logic a);
    if (COND_A) begin : cond_a
        assign a = 0;
    end
    else begin : default_case
    end
endmodule

module m(output logic a);
    always_comb a = 1'b1;
endmodule

module n #(bit [3:0] P = 4'hE) (output logic [3:0] a);
    for (genvar i = 0; i < 4; i++) begin : index
        if (P[i]) begin : valid
            m m1(.a(a[i]));
        end
    end
endmodule

module top;
    logic a, b;
    logic [3:0] c, d;
    testing t1(.a);
    testing #(.COND_A(1)) t2(.a(b));
    n n1(.a(c));
    n #(.P(4'hF)) n2(.a(d));
endmodule
