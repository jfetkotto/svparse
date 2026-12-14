
module m;
    wire clk;
    clocking cb @clk;
        input clk;
    endclocking

    int i;
    initial begin
        @cb i++;
        @(cb) i++;
        @(cb or posedge cb) i++;
        @(cb iff i > 0) i++;
        @(cb.clk) i++;
    end
endmodule
