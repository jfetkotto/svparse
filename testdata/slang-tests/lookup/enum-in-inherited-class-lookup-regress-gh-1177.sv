
package P;
    typedef class C1;

    class C2 extends C1;
        constraint c {
            if (e == A) {
            }
        }

        function f();
            enum {X, Y} z;
            z = X;
        endfunction
    endclass

    class C1;
        rand enum {A, B} e;
    endclass
endpackage
