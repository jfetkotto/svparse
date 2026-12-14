
typedef C;
function void foo;
    C::T::bar();
endfunction

class D;
    static function void bar;
    endfunction
endclass

class C;
    typedef D T;
endclass
