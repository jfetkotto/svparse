
package p;
    localparam int X = 1;
endpackage

module mod1;
    import p::*;
    localparam int V = X;
    localparam int W = p::X;
endmodule
