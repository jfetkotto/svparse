
module n;
    logic [17:1] foo;
endmodule

module m;
    var type(n.foo) asdf = 1;
endmodule
