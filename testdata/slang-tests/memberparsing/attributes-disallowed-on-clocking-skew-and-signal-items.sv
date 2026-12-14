
module m(input clk);
    logic a, b;
    clocking cb @(posedge clk);
        (* foo *) default input #1;
        (* foo *) input a;
        (* foo *) output #1 b;
        (* foo *) property p; a; endproperty
    endclocking
endmodule
