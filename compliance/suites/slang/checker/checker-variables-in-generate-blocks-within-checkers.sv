
checker c(event e);
    if (1) begin : g
        rand bit gv;
        assert property (@e gv == g.gv);
    end
    for (genvar i = 0; i < 2; i++) begin : f
        rand bit fv;
    end
    generate
        rand bit grv;
    endgenerate
endchecker

module n;
    if (1) begin : g
        rand bit x;
    end
endmodule

module m;
    logic clk;
    c i(posedge clk);
    n n1();
endmodule
