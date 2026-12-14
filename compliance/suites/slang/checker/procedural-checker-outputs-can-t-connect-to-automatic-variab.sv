
checker co(logic a, output bit o);
    always_comb o = a;
endchecker

module top;
    logic v, clk;
    bit sb, sd[2];
    always @(posedge clk) begin
        automatic bit ab;
        automatic int k = 1;
        co i1(v, sb);
        co i2(v, ab);
        co i3(v, sd[k]);
    end
endmodule
