
typedef logic [6:0] lt;
function automatic logic[7:0] foo;
    logic [7:0] a = 8'hff;
    lt b = lt'(a >> 1);
    return 8'(b);
endfunction

$static_assert(foo() == 8'h7f);
