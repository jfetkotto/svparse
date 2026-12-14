
package p;
    localparam int X = 2;
endpackage

package q;
    import p::X;
    localparam int Y = X;
endpackage

module mod2;
    import p::X;
    localparam int V = X;
    localparam int W = q::Y;
endmodule
