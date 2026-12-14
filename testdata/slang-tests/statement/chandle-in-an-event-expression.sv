
module top;
    chandle c1;
    int i;
    bit b;
    always @(c1) b = 1;
    always @(c1 or i) b = 1;
    initial @(c1 == null) b = 1;
    always @(i) b = (c1 == null);
endmodule
