
package a;
    import b::y;
    int x;
    export b::y;
endpackage

package b;
    import a::x;
    int y;
    export a::x;
endpackage

module top;
    import a::y;
    import b::x;
    int p = a::y + b::x;
endmodule
