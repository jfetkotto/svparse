
program worker #(parameter int LIMIT = 2) ();
    localparam int L = LIMIT * 2;
    int v;
    wire w;
    if (1) begin : blk
        logic q;
        localparam int K = 3;
    end
    function int f; return 5; endfunction
    task t; endtask
    initial $display("%0d", LIMIT);
endprogram

program reader;
    int r = top.w.LIMIT + top.w.f();
endprogram

module top;
    worker w();
    reader r();
    defparam w.LIMIT = 7;
    int x = w.LIMIT;
    int y = w.L;
    int z = w.blk.K;
    wire signed [31:0] a = w.v;
    wire b = w.w;
    wire c = w.blk.q;
    initial begin
        $display("%0d", w.f());
        w.t();
    end
endmodule
