
package p;
    int i;

    function foo;
        import p::i;
        import p::*;
    endfunction

    export p::i;
    export p::*;
endpackage
