
package p; localparam int x = 1; endpackage
package q; localparam int x = 2; endpackage

module m1;
    import p::*;
    localparam int a = x;
    import q::*;
    localparam int b = x;
endmodule

module m2;
    import p::*;
    import q::*;
    localparam int c = x;
endmodule
