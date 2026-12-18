
module m;
    localparam int Z = 0;
    bit clk;
    int x;
    covergroup cg(input int n) @(posedge clk);
        coverpoint x {
            bins a[0] = {[0:3]};
            bins b[-2] = {1};
            bins c[Z] = {[0:3]};
            bins d[2] = {[0:3]};
            bins e[n] = {[0:3]};
        }
    endgroup
endmodule
