
module m(input clk, a);
    clocking cb @(posedge clk);
        sequence s;
            @(posedge clk) a;
        endsequence

        property p;
            @(posedge clk) a;
        endproperty
    endclocking
endmodule
