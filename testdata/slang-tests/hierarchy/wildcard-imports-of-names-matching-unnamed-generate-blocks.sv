
package p;
    int genblk1 = 7;
endpackage

module top;
    import p::*;
    if (1) begin
        logic a;
    end
    int v;
    initial v = genblk1;
endmodule
