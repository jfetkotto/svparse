
package p; nettype q::b a; endpackage
package q; nettype p::a b; endpackage

package r;
    nettype logic [3:0] n0;
    nettype n0 n1;
    nettype n1 n2;
endpackage

module c(input q::b x);
endmodule

module m;
    p::a w;
    c c1(w);
endmodule
