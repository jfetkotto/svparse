
module Top #(parameter int A = 1, parameter int B = 1)();
    if (A == 1) begin : outer
        if (B == 1) begin : inner
            int x;
        end
    end
endmodule
