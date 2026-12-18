
package p;
    int genblk1;
endpackage

module top;
    import p::genblk1;
    typedef genblk2;

    if (1) logic a;
    if (1) logic b;

    typedef int genblk2;
endmodule
