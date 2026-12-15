
module top;
    checker c;
        initial forever #1 $display("x");
    endchecker
    c i1();
endmodule
