
module top;
    logic clk, rst, a, b;
    property p; a |-> b; endproperty
    sequence s; a ##1 b; endsequence

    c1: cover sequence (@(posedge clk) a |-> b);
    c2: cover sequence (@(posedge clk) not a);
    c3: cover sequence (@(posedge clk) disable iff (rst) a until b);
    c4: cover sequence (@(posedge clk) p);

    c5: cover sequence (@(posedge clk) disable iff (rst) s ##1 a);
    c6: cover sequence (@(posedge clk) (a ##1 b) and s);
    c7: cover sequence (@(negedge clk) a ##1 @(posedge clk) b);
endmodule
