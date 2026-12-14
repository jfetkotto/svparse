
package p1;
    import p2::*;
    typedef T T2;
endpackage

package p2;
    import p1::*;
    typedef T2 T;
endpackage

module m;
endmodule
