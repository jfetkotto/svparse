
module m #(parameter p);
    int i = $root.foo.baz;
    int j = foo.bar.baz;
endmodule

module top;
    initial $display("hello");
endmodule
