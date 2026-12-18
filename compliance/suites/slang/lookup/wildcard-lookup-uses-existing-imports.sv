
package p;
    int i;
endpackage

module n(input int i);
endmodule

module m;
    import p::*;
    n n1(.*);

    if (1) begin
        wire integer j = i;
    end
endmodule
