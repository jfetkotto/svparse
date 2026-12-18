
    // normal case
    function void foo1(int a, int b, int c, int d, int e);
    endfunction
    // case with trailing comma
    function void foo2(int a, int b, int c, int d, int e,);
    endfunction
    // case with duplicated comma
    function void foo3(int a, int b,, int c, int d, int e);
    endfunction
