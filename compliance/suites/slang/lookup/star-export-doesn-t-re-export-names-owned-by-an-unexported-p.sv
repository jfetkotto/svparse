
package p1;
    int x;
endpackage

package p2;
    int y;
endpackage

package m;
    import p1::*;
    import p2::*;
    export p2::*;
    int z = x;
endpackage

package user;
    import m::x;
endpackage
