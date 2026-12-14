
class A;
    function void foo; endfunction

    rand real a;
    rand int b[];
    constraint C {
        solve a before b.size(), b.size, foo();
    }
endclass
