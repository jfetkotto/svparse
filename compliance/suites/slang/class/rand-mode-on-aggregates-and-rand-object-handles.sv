
typedef struct {
    rand int a;
    rand int ua[3];
} S;

class A;
    rand int x;
    rand int mda[2][3];
    rand S s;
    rand S sa[3];
    rand A ro;
    rand A ha[2];
    A h;

    function void objectForm();
        h.rand_mode(0);
    endfunction

    function void variableForm();
        ro.rand_mode(0);
    endfunction
endclass

module m;
    A a;
    int r;
    initial begin
        // Omitting the index or member affects all of the elements.
        a.mda.rand_mode(0);
        a.mda[1].rand_mode(0);
        a.s.rand_mode(0);
        a.sa.rand_mode(0);
        a.sa[1].rand_mode(0);
        a.s.ua.rand_mode(0);

        // Individual elements and members can be selected.
        a.mda[1][2].rand_mode(0);
        a.sa[1].a.rand_mode(0);
        a.sa[1].ua[2].rand_mode(0);
        r = a.mda[1][2].rand_mode();
        r = a.sa[1].ua[2].rand_mode();

        // Object handles can be queried, since they're singular.
        a.ha.rand_mode(0);
        a.ha[1].rand_mode(0);
        r = a.ro.rand_mode();
        r = a.ha[1].rand_mode();
        a.ro.x.rand_mode(0);
    end
endmodule
