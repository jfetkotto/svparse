
function foo(int i);
    assert(i > 10) else $info("Not greater than 10: %0d", i);
    assert(i > 9) else $fatal(2);
endfunction

localparam p = foo(8);
