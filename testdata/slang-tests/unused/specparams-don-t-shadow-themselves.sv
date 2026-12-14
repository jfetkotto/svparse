
module m(input a, output b);
    specify
        specparam t = 1;
        (a => b) = t;
    endspecify
endmodule
