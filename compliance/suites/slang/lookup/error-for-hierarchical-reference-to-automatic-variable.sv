
module m;
    initial begin : foo
        automatic int asdf = 1;
        asdf++;
    end
    int j = foo.asdf;
endmodule
