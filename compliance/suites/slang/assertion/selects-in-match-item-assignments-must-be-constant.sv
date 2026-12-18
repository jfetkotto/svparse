
module top(input clk, input logic a, input int idx);
    localparam int P = 2;

    sequence s1;
        logic [3:0] lv; int k; int arr[4];
        (a, lv[idx] = a) ##1 (a, k = idx, arr[0] = 0) ##1 (a, arr[k]++) ##1 (a, lv[idx+:2] = 0)
            ##1 (a, lv[1] = a, lv[P] = a, lv[P-1:0] = 0) ##1 lv[0];
    endsequence

    sequence s2(int n); logic [3:0] lv; (a, lv[n] = a) ##1 lv[0]; endsequence

    assert property (@(posedge clk) s1);
    assert property (@(posedge clk) s2(1));
endmodule
