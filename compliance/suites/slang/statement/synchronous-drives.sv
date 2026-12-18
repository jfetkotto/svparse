
module m;
    int i;
    wire clk;
    default clocking cb @clk;
        output i;
        input a = i;
    endclocking

    initial begin
        cb.i <= 1;
        cb.a <= 2;
        cb.i = 3;

        cb.i <= #3 1;   // bad
        cb.i[1] <= ##3 1'b1;  // ok

        i <= ##3 1; // bad
        {cb.i, cb.i[1]} <= 3; // bad
    end

    int j;
    assign j = 1;

    clocking cb2 @clk;
        output j;
    endclocking

    assign cb2.j = 3;

    int k = cb.i;
endmodule
