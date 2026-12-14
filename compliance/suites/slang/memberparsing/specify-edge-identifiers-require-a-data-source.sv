
module m(input clk, d, output out);
    specify
        (posedge clk => out) = 1;
        (negedge clk *> out) = 1;
        ifnone (edge clk => out) = 1;
        ifnone (posedge clk => (out : d)) = 1;
        (posedge clk => (out : d)) = 1;
        if (d) (clk => out) = 2;
        ifnone (clk => out) = 1;
    endspecify
endmodule
