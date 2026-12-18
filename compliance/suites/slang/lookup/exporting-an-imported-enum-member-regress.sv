
package p1;
    typedef enum { A, B } asdf_t;
endpackage

package p2;
    import p1::*;
    export p1::A;
endpackage
