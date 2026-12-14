
package p;
    struct { logic [10:0] x; } s2;
endpackage
module m;
    import p::*;
    if (1) begin : s1
        initial s2.x = 1;
    end
    logic s2;
endmodule
