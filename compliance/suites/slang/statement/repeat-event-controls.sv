
module m;
    logic clk;
    int a;
    int foo[3];
    initial begin
        a = repeat (3) @(clk) a + 1;
        a = repeat (3) ;
        a = repeat (foo) @(clk) a + 1;
        a = repeat (3) #4 a + 1;
    end
endmodule
