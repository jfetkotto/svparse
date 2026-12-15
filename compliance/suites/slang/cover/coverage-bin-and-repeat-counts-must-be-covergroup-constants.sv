
module m;
    localparam int P = 3;
    bit clk;
    int x, v;
    const int G = 2;

    covergroup cg(ref int r, input int a) @(posedge clk);
        coverpoint x {
            bins b1[v] = {[0:10]};
            bins b2 = (1 [* v]);
            bins b3[r] = {[0:10]};
            bins b4 = (1 [-> 1:r]);
            bins b5[a] = {[0:10]};
            bins b6[P + G] = {[0:10]};
            bins b7 = (1 [* P]), (2 [= 1:a]);
        }
    endgroup

    class C;
        const int k = 4;
        int nonc;
        int y;
        covergroup cgc @(posedge clk);
            coverpoint y {
                bins b1[k] = {[0:10]};
                bins b2[nonc] = {[0:10]};
            }
        endgroup
        function new; cgc = new; endfunction
    endclass

    cg c = new(v, 2);
endmodule
