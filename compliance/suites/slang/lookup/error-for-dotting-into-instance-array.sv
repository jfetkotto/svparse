
module m;
    int i;
endmodule

module n;
    m m1[3] ();
    initial m1.i = 1;
endmodule
