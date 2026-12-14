
class A;
    extern function enum {B,C} f(enum {D,E} p, int i = $bits(enum {F}));
endclass

function enum {B,C} A::f(enum {D,E} p, int i = $bits(enum {F}));
    int j[] = '{B, D, F};
endfunction

interface I;
    modport m(import function enum{A,B} foo(enum{C,D} a = C,
              int i = $bits(enum{E,F}), int j = B));

    function automatic enum{A,B} foo(enum{C,D} a = C,
                                     int i = $bits(enum{E,F}),
                                     int j = B);
        int q[] = '{A, C, E};
    endfunction
endinterface
