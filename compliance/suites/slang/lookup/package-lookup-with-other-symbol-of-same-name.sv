
package p;
    logic x;
endpackage

module m;
    enum { p = 1 } sdf;
    wire i = p::x;
endmodule
