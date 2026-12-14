
parameter int bar = 255;
module top;
    foo #(.width(8), .bar(bar)) f();
endmodule
