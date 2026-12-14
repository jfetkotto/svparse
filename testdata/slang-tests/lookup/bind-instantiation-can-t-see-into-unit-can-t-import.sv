
`default_nettype none

module m;
    import p::*;
endmodule

logic foo;
logic x;
int j;

module n #(parameter int i)
          (input logic a, b, foo);
endmodule

checker c (logic t, bar);
endchecker

package p;
    logic bar;
endpackage

module top;
    bind m n #(.i(j)) n1(.a(x), .b(bar), .foo);
    bind m c c1(.t(x), .bar);
endmodule
