
module m;
    sequence s1; a ##1 b endsequence : s1
    sequence s2; a ##1 b; endsequence
    property p1; s1 endproperty
    property p2; s2; endproperty
endmodule
