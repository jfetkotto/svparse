
class A;
    bit x;
    covergroup g @(x);
        coverpoint x;
    endgroup
    function new;
        g = new;
    endfunction
    function void f;
        g = new;
    endfunction
endclass

class B extends A;
    function new;
        g = new;
    endfunction
endclass

class Other;
    A a;
    function new;
        a = new;
        a.g = new;
    endfunction
endclass
