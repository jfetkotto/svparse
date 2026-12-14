
logic unit_n;
package p;
    logic pn;
endpackage

module m(input data, clk);
    import p::*;
    reg [3:0] nv;
    real nr;
    bit nb;
    reg n1;
    logic n2;
    specify
        $setup(data, posedge clk, 10, nv);
        $setup(data, posedge clk, 10, nr);
        $setup(data, posedge clk, 10, unit_n);
        $setup(data, posedge clk, 10, pn);
        $hold(posedge clk, data, 10, nb);
        $hold(posedge clk, data, 10, n1);
        $width(posedge clk, 10, 0, n2);
    endspecify
endmodule
