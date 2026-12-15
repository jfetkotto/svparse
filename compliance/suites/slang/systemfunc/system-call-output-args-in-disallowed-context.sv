
module m;
    int i;
    wire j;
    assign j = $ferror(i, i);
endmodule
