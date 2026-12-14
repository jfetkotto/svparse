
module top;
    let f(int x) = x;
    let g(x) = x;
    let h(x) = x + 1;
    int q, r;
    int a[4];
    wire [31:0] s;
    initial f(q) = 1;
    initial g(r) = 1;
    assign g(s) = 1;
    initial begin
        q = f(r);
        r = g(q);
        a[h(1)] = 0;
    end
endmodule
