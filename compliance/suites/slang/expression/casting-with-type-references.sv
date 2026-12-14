
module m;
    bit [12:0] a, b;
    var type(a+b) c, d;
    initial c = type(a+13'd3)'(d[7:0]);
endmodule
