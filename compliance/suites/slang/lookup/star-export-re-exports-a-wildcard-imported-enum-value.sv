
package p1;
    enum { AVAL, BVAL } e1;
endpackage

package m;
    import p1::*;
    export p1::*;
    int z = AVAL;
endpackage

package user;
    import m::AVAL;
    int w = AVAL;
endpackage
