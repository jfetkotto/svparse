
module m(output logic a, output logic [3:0] b, output tri1 c, output logic d = 0,
         output logic e, output wire f, output logic g, output logic h,
         output logic _, (* unused *) output logic j, output logic k);
    always_comb a = 1;
    initial for (int idx = 0; idx < 4; idx++) b[idx] = 0;

    task automatic tk(output logic x); x = 1; endtask
    initial tk(e);

    pullup(f);
    initial g = $random;
    unknown u(.k);
endmodule

module top;
    logic a, d, e, g, h, j, k;
    logic [3:0] b;
    wire c, f;
    m m1(.*, ._());
    assign m1.h = 1;
endmodule
