
module m;
    localparam string S = "1";
    class C; endclass
    C h;
    bit clk;
    int x;
    covergroup cg @(posedge clk);
        coverpoint x {
            bins a[] = {[0:10]} with (S);
            bins b[] = {[0:10]} with (item > 5 ? S : "");
            bins c[] = {[0:10]} with (h);
            bins d[] = {[0:10]} with (item > 5 ? 1 : 0);
            bins e[] = {[0:10]} with (real'(item) > 1.5);
        }
    endgroup
endmodule
