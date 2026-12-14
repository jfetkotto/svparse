
program p(input i);
    wire j = i;
endprogram

module m;
    wire k = p.j;
endmodule
