
class C;
    int x[2];
    function byte g(); return 8'h41; endfunction
endclass

module top;
    localparam string ps = "abc";
    localparam byte b1 = ps.toupper[0];
    localparam byte b2 = ps.toupper()[0];
    int qi[$] = '{3, 1, 2};
    C c = new;
    bit b;
    int r;
    initial begin
        r = qi.min[0];
        r = qi.min()[0];
        b = c.g[0];
        b = c.g()[0];
        r = c.x[0];
    end
endmodule
