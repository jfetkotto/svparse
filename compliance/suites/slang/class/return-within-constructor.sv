
class A;
    function new;
        return;
    endfunction
endclass

class B;
    extern function new;
endclass

function B::new;
    return;
endfunction
