
module m;
    n #($bitstoreal(64'h7ff8000000000000)) n1();
    n #($bitstoreal(64'h7ff8000000000000)) n2();
    n #($bitstoreal(64'h7ff8000000000001)) n3();
endmodule

module n #(parameter real p = 1.0);
endmodule
