
class C;
    int asdf;
    function void bar; endfunction
endclass

class extends C;
    static function void baz; bar(); endfunction
    static int z = asdf;
endclass

class D;
    int x;
    function void foo; endfunction

    class
        static int y = x + 1;
        function void func; foo(); endfunction
    endclass
endclass
