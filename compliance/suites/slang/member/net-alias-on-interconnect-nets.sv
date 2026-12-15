
module m;
    interconnect a, b, c, f;
    interconnect [3:0] d, e;
    alias a = b;
    alias c = f;
    alias d = e;
endmodule

module n;
    interconnect a, b, c;
    alias a = b = c;
endmodule
