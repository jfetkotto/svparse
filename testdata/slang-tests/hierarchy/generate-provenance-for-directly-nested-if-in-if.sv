
module Top #(parameter int A = 1, parameter int B = 1)();
    if (A == 1)
        if (B == 1) begin : t
            int x;
        end
        else begin : f
            int y;
        end
endmodule
