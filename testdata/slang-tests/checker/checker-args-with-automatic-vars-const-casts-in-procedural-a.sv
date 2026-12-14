
module m(input clk);
    checker c(a, b, event ev);
        always_comb begin
            q1: assert #0 (a);
            q2: assert final (b);
        end
        initial q3: assert (a && b);
        always_ff @ev q4: assert property (a);
    endchecker

    logic v;
    initial begin
        automatic bit x;
        c c1(const'(v), x, posedge clk);
    end
endmodule
