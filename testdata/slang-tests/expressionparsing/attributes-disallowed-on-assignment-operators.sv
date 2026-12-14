
module m (input a, b, output c);
    assign c = (* foo *) a + (* foo *) b;
endmodule
