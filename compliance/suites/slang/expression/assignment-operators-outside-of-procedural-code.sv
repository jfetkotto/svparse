
module top;
    int a, b;
    int x = (a = 1);
    int y = a++;
    class C;
        int p;
        int q = (p = 1);
    endclass
    C c = new;
    for (genvar g = 0; g < 2; g++) begin : gb
        int v = (b += g);
    end
    bit clk;
    covergroup cg @(posedge clk);
        coverpoint (a = b);
    endgroup
    cg cg_i = new;

    initial begin
        static int z = (a = 2);
        automatic int w = a++;
        x = (a = 1);
        y = b++;
    end
    function automatic int f(int k);
        int m = (k = 3);
        return m;
    endfunction
endmodule
