
class A;
    function :initial :final foo();
    endfunction
endclass

class B extends A;
    extern task :extends bar();

    function :final :initial :initial :extends func1; endfunction

    pure virtual function :final int blah();

    static function :initial sf1; endfunction
endclass

function :extends B::bar();
endfunction

class C;
    function :extends f; endfunction
endclass
