
module m;
    bit clk;
    int v;
    covergroup cg(input int n) @(posedge clk);
        coverpoint v {
            bins a = (0);
            bins b = ([0:1]);
            bins c = (0[*1]);
            bins d = ([0:1][*1:1]);
            bins e[] = (1 => 2), (0);
            bins f1 = (0 => 1);
            bins f2 = ([0:1] => 2);
            bins f3 = (0[*2]);
            bins f4 = (0[*1:2]);
            bins f5 = (0[*n]);
            bins f6 = (0[->1]);
        }
    endgroup
endmodule
