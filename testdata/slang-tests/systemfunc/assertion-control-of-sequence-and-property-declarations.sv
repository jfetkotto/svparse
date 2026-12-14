
module m;
    logic clk, a;
    sequence sq; a; endsequence
    property pr; a; endproperty
    let l = a;
    a1: assert property (@(posedge clk) a);

    initial begin
        $assertoff(0, sq);
        $assertoff(0, pr);
        $assertcontrol(3, , , , l);
        $assertoff(0, a1);
        $asserton(0, m);
    end
endmodule
