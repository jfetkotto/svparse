
function foo foo;
endfunction

class A;
    extern function bar bar;
endclass

function bar A::bar;
endfunction
