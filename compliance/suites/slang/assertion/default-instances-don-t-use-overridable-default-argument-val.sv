
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking

    sequence q(int n = 0); int x; (a, x = 1)[*n]; endsequence
    property p(int n = 0); a[*n] |-> b; endproperty

    assert property (q(1));
    assert property (p(1));
    assert property (q());
endmodule
