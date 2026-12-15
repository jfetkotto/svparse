
package p;
    int x;
endpackage

package q;
    int z;
endpackage

package m;
    import q::*;
    export p::x;
endpackage
