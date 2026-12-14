
package p;
    checker c(q);
        d d1(q);
    endchecker

    checker d(r);
        string a;
        logic b,c,d,e;

        assert property (a ##1 b ##[+] c ##[*] d ##[1:5] e & r);
    endchecker
endpackage

module m;
    p::c c1(1);
    p::c c2($);

    checker e(q);
        f f1(q);
    endchecker

    checker f(r);
        int foo[$];
        int j = foo + r;
    endchecker

    e e1(5);
endmodule
