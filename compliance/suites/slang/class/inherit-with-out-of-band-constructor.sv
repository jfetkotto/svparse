
class A;
    extern function new(int i);
endclass

class B extends A;
    function new;
    endfunction
endclass

function A::new(int i);
endfunction
