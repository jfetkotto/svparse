
module m;
    typedef logic[1:0] asdf;
    struct { asdf a; } blah;
    localparam int i = $bits(blah.a);
endmodule
