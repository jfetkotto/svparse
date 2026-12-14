
module test;
    logic clk, a, b, c, d;
    localparam int P = -1;
    int n = -1;

    clocking cb1 @(posedge clk);
        output #(-1ns) a;
        input #(-2.0) b;
        input #(4'bx) c;
        output #(1ns) d;
    endclocking

    default clocking cb2 @(posedge clk);
        default input #(2.0) output #(3);
        input a;
        output d;
    endclocking

    initial begin
        ##(-1);
        ##P;
        cb2.d <= ##(-2) 1;
        ##(2'bx1);
        ##n;
        ##1;
        cb2.d <= ##(2) 1;
    end
endmodule
