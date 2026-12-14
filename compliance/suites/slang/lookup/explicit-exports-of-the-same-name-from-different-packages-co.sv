
package a;
    int x;
endpackage

package b;
    int x;
endpackage

package m;
    import a::*;
    import b::*;
    export a::x;
    export b::x;
endpackage
