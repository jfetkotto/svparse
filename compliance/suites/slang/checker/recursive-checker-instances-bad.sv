
package p;
    checker c(q);
        c c_next(q + 1);
    endchecker
endpackage

module m;
    p::c c1(1);
endmodule
