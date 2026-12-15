
module top;
    logic clk, a, b, c, d, e;
    default clocking @(posedge clk); endclocking

    sequence s1; int x; a ##1 (x == 1); endsequence
    sequence s2; int x; (a ##1 (b, x = d) ##1 c) or (d ##1 (e == x)); endsequence
    property p1; int x; a ##1 (x == 1) |-> b; endproperty
    sequence s3(s); int x; ((a, x = 1) or s) ##1 (x == 1); endsequence

    sequence s4(s); int x; (s, x = 1) ##1 (x == 1); endsequence
    sequence s5(int n); int x; (a, x = 1)[*n] ##1 (x == 1); endsequence
    sequence s6(local input int x); a ##1 (x == 1); endsequence
    sequence s7(int n = 0); int x; (a, x = 1)[*n] ##1 (x == 1); endsequence
    property p2(cond); int x; (a, x = 1) |-> if (cond) (x == 1) else (x == 0); endproperty
    sequence s8(int v); int x; logic [3:0] lv; (a, x = v, lv[v] = a) ##1 (x == v) ##1 lv[0];
    endsequence

    a1: assert property (s1);
    a2: assert property (s7(2));
endmodule
