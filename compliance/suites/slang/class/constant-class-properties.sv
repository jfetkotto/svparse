
class A;
    static const int i; // initializer required
    const int j = 1; // ok
    const int k; // ok

    function new;
        j = 2; // bad
        k = 2; // ok
    endfunction

    function void bar;
        k = 3; //bad
    endfunction
endclass
