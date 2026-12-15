
module m;
    bit clk;
    int v;
    covergroup cg @(posedge clk);
        coverpoint v {
            bins a[] = (3 [= 2]);
            bins b[] = (1 => 3 [-> 1]);
            bins c[] = (1 => 2 [= 3:6] => 5), (1 => 2);
            bins d1 = (3 [= 2]);
            bins d2 = (1 => 3 [-> 1]);
            bins d3[] = (1 => 3 [* 2]), (1, 2 => 5), (1 => 2 [* 1:3]);
            ignore_bins i1 = (3 [= 2]);
            ignore_bins i2 = (1 => 3 [-> 2:3]);
            illegal_bins i3 = (1 => 3 [-> 1]);
            illegal_bins i4 = (3 [= 1:2] => 4);
            ignore_bins i5 = (1 => 3 [* 2]);
            illegal_bins i6 = (5 => 6 => 7);
        }
    endgroup
endmodule
