
primitive u(output o, input a);
`resetall
    table 0 : 0; 1 : 1; endtable
endprimitive
`resetall
checker c;
`default_nettype none
endchecker
`resetall
config cfg;
`resetall
    design m;
endconfig
`resetall
module m;
    checker c2;
    endchecker
`resetall
endmodule
