
module m #(parameter int foo, string bar, real baz);
    localparam int j = foo + int'(bar == "asdf" ? baz : 0);
endmodule
