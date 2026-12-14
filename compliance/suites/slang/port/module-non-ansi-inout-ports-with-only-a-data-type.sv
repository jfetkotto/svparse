
`default_nettype tri
module test(a, b, c);
    inout integer a;
    inout logic [3:0] b;
    inout var logic c;  // Error, variable can't be inout
    assign a = 1;
endmodule
