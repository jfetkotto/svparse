
task int t;
endtask

function int this.bar;
endfunction

class C;
    task new();
    endtask

    function int new();
    endfunction

    function new::bar();
    endfunction
endclass

function new();
endfunction

function C::D::baz();
endfunction
