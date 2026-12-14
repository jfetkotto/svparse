
package p;
    typedef enum { A = 8, B = 9 } et;
endpackage

module m #(parameter int foo, string bar, real baz, p::et e);
    localparam int j = foo + int'(bar == "asdf" ? baz : 0) + int'(e);
endmodule
